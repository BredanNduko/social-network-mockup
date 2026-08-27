package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/auth"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/models"
)

type ChatHandler struct {
	DB            *sql.DB
	Notifications *NotificationHandler
}

func NewChatHandler(db *sql.DB, notifications *NotificationHandler) *ChatHandler {
	return &ChatHandler{DB: db, Notifications: notifications}
}

type sendChatMessageRequest struct {
	RecipientID string `json:"recipient_id"`
	Content     string `json:"content"`
}

func chatUserID(id int64) string { return fmt.Sprint(id) }

func (h *ChatHandler) PrivateHistory(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	userID := chatUserID(user.ID)
	otherID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/chat/private/"), "/messages")
	otherID = strings.Trim(otherID, "/")
	if otherID == "" || otherID == userID {
		person3Error(w, http.StatusBadRequest, "valid recipient id is required")
		return
	}
	if !h.canPrivateChat(userID, otherID) {
		person3Error(w, http.StatusForbidden, "private chat requires one user to follow the other")
		return
	}

	rows, err := h.DB.Query(`
		SELECT id, sender_id, recipient_id, content, created_at
		FROM messages
		WHERE (sender_id = ? AND recipient_id = ?)
		   OR (sender_id = ? AND recipient_id = ?)
		ORDER BY created_at ASC
	`, userID, otherID, otherID, userID)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load private messages")
		return
	}
	defer rows.Close()
	messages := make([]models.Message, 0)
	for rows.Next() {
		var m models.Message
		if err := rows.Scan(&m.ID, &m.SenderID, &m.RecipientID, &m.Content, &m.CreatedAt); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to read private messages")
			return
		}
		messages = append(messages, m)
	}
	person3JSON(w, http.StatusOK, map[string]any{"messages": messages})
}

func (h *ChatHandler) SendPrivate(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	userID := chatUserID(user.ID)
	otherID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/chat/private/"), "/messages")
	otherID = strings.Trim(otherID, "/")
	var req sendChatMessageRequest
	if err := person3DecodeJSON(r, &req); err != nil {
		person3Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if otherID == "" {
		otherID = strings.TrimSpace(req.RecipientID)
	}
	if otherID == "" || otherID == userID {
		person3Error(w, http.StatusBadRequest, "valid recipient id is required")
		return
	}
	if !h.canPrivateChat(userID, otherID) {
		person3Error(w, http.StatusForbidden, "private chat requires one user to follow the other")
		return
	}
	req.Content = strings.TrimSpace(req.Content)
	if req.Content == "" || len([]rune(req.Content)) > 5000 {
		person3Error(w, http.StatusBadRequest, "message content must contain 1 to 5000 characters")
		return
	}
	id, err := newPerson3ID()
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to generate message id")
		return
	}
	now := time.Now().UTC()
	if _, err = h.DB.Exec(`
		INSERT INTO messages (id, sender_id, recipient_id, content, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, id, userID, otherID, req.Content, now); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to save message")
		return
	}
	if h.Notifications != nil {
		_ = h.Notifications.CreateNotification(otherID, "private_message", map[string]string{
			"sender_id": userID, "message_id": id,
		})
	}
	person3JSON(w, http.StatusCreated, models.Message{ID: id, SenderID: userID, RecipientID: otherID, Content: req.Content, CreatedAt: now})
}

func (h *ChatHandler) GroupHistory(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	userID := chatUserID(user.ID)
	groupID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/chat/groups/"), "/messages")
	groupID = strings.Trim(groupID, "/")
	if groupID == "" || !h.isGroupMember(groupID, userID) {
		person3Error(w, http.StatusForbidden, "group membership required")
		return
	}
	rows, err := h.DB.Query(`
		SELECT id, group_id, sender_id, content, created_at
		FROM group_messages WHERE group_id = ? ORDER BY created_at ASC
	`, groupID)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load group messages")
		return
	}
	defer rows.Close()
	messages := make([]models.GroupMessage, 0)
	for rows.Next() {
		var m models.GroupMessage
		if err := rows.Scan(&m.ID, &m.GroupID, &m.SenderID, &m.Content, &m.CreatedAt); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to read group messages")
			return
		}
		messages = append(messages, m)
	}
	person3JSON(w, http.StatusOK, map[string]any{"messages": messages})
}

func (h *ChatHandler) SendGroup(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	userID := chatUserID(user.ID)
	groupID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/chat/groups/"), "/messages")
	groupID = strings.Trim(groupID, "/")
	if groupID == "" || !h.isGroupMember(groupID, userID) {
		person3Error(w, http.StatusForbidden, "group membership required")
		return
	}
	var req sendChatMessageRequest
	if err := person3DecodeJSON(r, &req); err != nil {
		person3Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Content = strings.TrimSpace(req.Content)
	if req.Content == "" || len([]rune(req.Content)) > 5000 {
		person3Error(w, http.StatusBadRequest, "message content must contain 1 to 5000 characters")
		return
	}
	id, err := newPerson3ID()
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to generate message id")
		return
	}
	now := time.Now().UTC()
	if _, err = h.DB.Exec(`
		INSERT INTO group_messages (id, group_id, sender_id, content, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, id, groupID, userID, req.Content, now); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to save group message")
		return
	}
	h.notifyGroupMembers(groupID, userID, id)
	person3JSON(w, http.StatusCreated, models.GroupMessage{ID: id, GroupID: groupID, SenderID: userID, Content: req.Content, CreatedAt: now})
}

func (h *ChatHandler) notifyGroupMembers(groupID, senderID, messageID string) {
	if h.Notifications == nil {
		return
	}
	rows, err := h.DB.Query(`SELECT user_id FROM group_members WHERE group_id = ? AND user_id <> ?`, groupID, senderID)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var userID string
		if rows.Scan(&userID) == nil {
			_ = h.Notifications.CreateNotification(userID, "group_message", map[string]string{
				"group_id": groupID, "sender_id": senderID, "message_id": messageID,
			})
		}
	}
}

// canPrivateChat deliberately accepts either direction. The project requirement
// says a private conversation is available when at least one user follows the other.
func (h *ChatHandler) canPrivateChat(userID, otherID string) bool {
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

func (h *ChatHandler) isGroupMember(groupID, userID string) bool {
	var exists bool
	err := h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ?)`, groupID, userID).Scan(&exists)
	return err == nil && exists
}
