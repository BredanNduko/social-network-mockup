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
	DB *sql.DB
}

func NewChatHandler(db *sql.DB) *ChatHandler {
	return &ChatHandler{DB: db}
}

func (h *ChatHandler) People(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	like := "%" + query + "%"
	rows, err := h.DB.Query(`
		SELECT u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''),
		       COALESCE(u.avatar_path, ''), u.is_public,
		       COALESCE((SELECT m.content FROM messages m
		          WHERE (m.sender_id = ? AND m.recipient_id = u.id)
		             OR (m.sender_id = u.id AND m.recipient_id = ?)
		          ORDER BY m.created_at DESC LIMIT 1), ''),
		       COALESCE((SELECT CAST(m.created_at AS TEXT) FROM messages m
		          WHERE (m.sender_id = ? AND m.recipient_id = u.id)
		             OR (m.sender_id = u.id AND m.recipient_id = ?)
		          ORDER BY m.created_at DESC LIMIT 1), '')
		FROM users u
		WHERE u.id <> ?
		  AND EXISTS (SELECT 1 FROM followers f
		    WHERE f.status = 'accepted' AND
		      ((f.follower_id = ? AND f.followee_id = u.id)
		       OR (f.follower_id = u.id AND f.followee_id = ?)))
		  AND (u.first_name LIKE ? OR u.last_name LIKE ? OR COALESCE(u.nickname, '') LIKE ?)
		ORDER BY COALESCE((SELECT MAX(m.created_at) FROM messages m
		  WHERE (m.sender_id = ? AND m.recipient_id = u.id)
		     OR (m.sender_id = u.id AND m.recipient_id = ?)), '') DESC,
		  u.first_name, u.last_name
	`, user.ID, user.ID, user.ID, user.ID, user.ID, user.ID, user.ID, like, like, like, user.ID, user.ID)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load chat people")
		return
	}
	defer rows.Close()
	people := make([]models.ChatPerson, 0)
	for rows.Next() {
		var person models.ChatPerson
		if err := rows.Scan(&person.ID, &person.FirstName, &person.LastName, &person.Nickname, &person.AvatarPath, &person.IsPublic, &person.LastMessage, &person.LastMessageAt); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to read chat people")
			return
		}
		person.IsPrivate = !person.IsPublic
		people = append(people, person)
	}
	if err := rows.Err(); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to read chat people")
		return
	}
	person3JSON(w, http.StatusOK, map[string]any{"people": people})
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
	if err := rows.Err(); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to read private messages")
		return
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
		SELECT gm.id, gm.group_id, gm.sender_id, gm.content, gm.created_at,
		       TRIM(u.first_name || ' ' || u.last_name), COALESCE(u.avatar_path, '')
		FROM group_messages gm JOIN users u ON u.id = gm.sender_id
		WHERE gm.group_id = ? ORDER BY gm.created_at ASC
	`, groupID)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load group messages")
		return
	}
	defer rows.Close()
	messages := make([]models.GroupMessage, 0)
	for rows.Next() {
		var m models.GroupMessage
		if err := rows.Scan(&m.ID, &m.GroupID, &m.SenderID, &m.Content, &m.CreatedAt, &m.SenderName, &m.AvatarPath); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to read group messages")
			return
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to read group messages")
		return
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
	var senderName, avatarPath string
	_ = h.DB.QueryRow(`SELECT TRIM(first_name || ' ' || last_name), COALESCE(avatar_path, '') FROM users WHERE id = ?`, userID).Scan(&senderName, &avatarPath)
	person3JSON(w, http.StatusCreated, models.GroupMessage{ID: id, GroupID: groupID, SenderID: userID, Content: req.Content, CreatedAt: now, SenderName: senderName, AvatarPath: avatarPath})
}

// canPrivateChat deliberately accepts either direction. The project requirement
// says a private conversation is available when at least one user follows the other.
func (h *ChatHandler) canPrivateChat(userID, otherID string) bool {
	var exists bool
	err := h.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM followers
			WHERE status = 'accepted'
			  AND ((follower_id = ? AND followee_id = ?)
			   OR (follower_id = ? AND followee_id = ?))
		)
	`, userID, otherID, otherID, userID).Scan(&exists)
	return err == nil && exists
}

func (h *ChatHandler) isGroupMember(groupID, userID string) bool {
	var exists bool
	err := h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ?)`, groupID, userID).Scan(&exists)
	return err == nil && exists
}
