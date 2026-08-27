package websocket

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/auth"
)

type Handler struct {
	DB            *sql.DB
	Hub           *Hub
	Notifications notificationCreator
}

type notificationCreator interface {
	CreateNotification(userID, notificationType string, payload any) error
}

func NewHandler(db *sql.DB, hub *Hub, notifications notificationCreator) *Handler {
	return &Handler{DB: db, Hub: hub, Notifications: notifications}
}

type incomingMessage struct {
	Type        string `json:"type"`
	RecipientID string `json:"recipient_id,omitempty"`
	GroupID     string `json:"group_id,omitempty"`
	Content     string `json:"content"`
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}
	upgrader := websocket.Upgrader{
		ReadBufferSize: 1024, WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			// Authentication is session-cookie based. Person1 can tighten this to
			// a configured allow-list if the deployment requires it.
			return true
		},
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	userID := fmt.Sprint(user.ID)
	groupIDs, err := h.userGroups(userID)
	if err != nil {
		_ = conn.Close()
		return
	}
	client := NewClient(conn, userID, groupIDs)
	h.Hub.AddClient(client)
	defer h.Hub.RemoveClient(client)
	go client.WritePump()
	client.ReadPump(h.handleMessage)
}

func (h *Handler) handleMessage(client *Client, raw []byte) {
	var msg incomingMessage
	if err := unmarshalIncoming(raw, &msg); err != nil {
		client.Send(EncodeEnvelope("error", map[string]string{"message": "invalid message payload"}))
		return
	}
	msg.Type = strings.ToLower(strings.TrimSpace(msg.Type))
	msg.Content = strings.TrimSpace(msg.Content)
	if msg.Content == "" || len([]rune(msg.Content)) > 5000 {
		client.Send(EncodeEnvelope("error", map[string]string{"message": "message content must contain 1 to 5000 characters"}))
		return
	}
	switch msg.Type {
	case "private_message":
		h.handlePrivateMessage(client, msg)
	case "group_message":
		h.handleGroupMessage(client, msg)
	default:
		client.Send(EncodeEnvelope("error", map[string]string{"message": "unsupported message type"}))
	}
}

func (h *Handler) handlePrivateMessage(client *Client, msg incomingMessage) {
	if msg.RecipientID == "" || msg.RecipientID == client.UserID {
		client.Send(EncodeEnvelope("error", map[string]string{"message": "valid recipient_id is required"}))
		return
	}
	if !h.canPrivateChat(client.UserID, msg.RecipientID) {
		client.Send(EncodeEnvelope("error", map[string]string{"message": "private chat requires one user to follow the other"}))
		return
	}
	id, err := newWebsocketID()
	if err != nil {
		client.Send(EncodeEnvelope("error", map[string]string{"message": "failed to create message id"}))
		return
	}
	now := time.Now().UTC()
	if _, err = h.DB.Exec(`
		INSERT INTO messages (id, sender_id, recipient_id, content, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, id, client.UserID, msg.RecipientID, msg.Content, now); err != nil {
		client.Send(EncodeEnvelope("error", map[string]string{"message": "failed to save message"}))
		return
	}
	payload := EncodeEnvelope("private_message", map[string]any{
		"id": id, "sender_id": client.UserID, "recipient_id": msg.RecipientID,
		"content": msg.Content, "created_at": now,
	})
	h.Hub.SendToUser(msg.RecipientID, payload)
	client.Send(payload)
	if h.Notifications != nil {
		_ = h.Notifications.CreateNotification(msg.RecipientID, "private_message", map[string]string{
			"sender_id": client.UserID, "message_id": id,
		})
	}
}

func (h *Handler) handleGroupMessage(client *Client, msg incomingMessage) {
	if msg.GroupID == "" {
		client.Send(EncodeEnvelope("error", map[string]string{"message": "group_id is required"}))
		return
	}
	if !h.isGroupMember(msg.GroupID, client.UserID) {
		client.Send(EncodeEnvelope("error", map[string]string{"message": "group membership required"}))
		return
	}
	id, err := newWebsocketID()
	if err != nil {
		client.Send(EncodeEnvelope("error", map[string]string{"message": "failed to create message id"}))
		return
	}
	now := time.Now().UTC()
	if _, err = h.DB.Exec(`
		INSERT INTO group_messages (id, group_id, sender_id, content, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, id, msg.GroupID, client.UserID, msg.Content, now); err != nil {
		client.Send(EncodeEnvelope("error", map[string]string{"message": "failed to save group message"}))
		return
	}
	payload := EncodeEnvelope("group_message", map[string]any{
		"id": id, "group_id": msg.GroupID, "sender_id": client.UserID,
		"content": msg.Content, "created_at": now,
	})
	h.Hub.SendToGroup(msg.GroupID, payload)
	if h.Notifications != nil {
		rows, err := h.DB.Query(`SELECT user_id FROM group_members WHERE group_id = ? AND user_id <> ?`, msg.GroupID, client.UserID)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var userID string
				if rows.Scan(&userID) == nil {
					_ = h.Notifications.CreateNotification(userID, "group_message", map[string]string{
						"group_id": msg.GroupID, "sender_id": client.UserID, "message_id": id,
					})
				}
			}
		}
	}
}

func (h *Handler) userGroups(userID string) ([]string, error) {
	rows, err := h.DB.Query(`SELECT group_id FROM group_members WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (h *Handler) isGroupMember(groupID, userID string) bool {
	var exists bool
	return h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ?)`, groupID, userID).Scan(&exists) == nil && exists
}

func (h *Handler) canPrivateChat(userID, otherID string) bool {
	var exists bool
	err := h.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM followers
			WHERE (follower_id = ? AND followee_id = ?)
			   OR (follower_id = ? AND followee_id = ?)
		)
	`, userID, otherID, otherID, userID).Scan(&exists)
	return err == nil && exists
}
