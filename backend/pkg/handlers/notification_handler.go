package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/auth"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/models"
	ws "learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/websocket"
)

type NotificationHandler struct {
	DB  *sql.DB
	Hub *ws.Hub
}

func NewNotificationHandler(db *sql.DB) *NotificationHandler {
	return &NotificationHandler{DB: db}
}

func (h *NotificationHandler) SetHub(hub *ws.Hub) {
	h.Hub = hub
}

// CreateNotification is the shared persistence boundary for other backend
// domains. Follow/group/event handlers should call this instead of inserting
// notifications directly.
func (h *NotificationHandler) CreateNotification(userID, notificationType string, payload any) error {
	if h == nil || h.DB == nil {
		return errors.New("notification handler is not initialized")
	}
	userID = strings.TrimSpace(userID)
	notificationType = strings.TrimSpace(notificationType)
	if userID == "" || notificationType == "" {
		return errors.New("notification user and type are required")
	}

	id, err := newPerson3ID()
	if err != nil {
		return err
	}

	payloadJSON := person3PayloadString(payload)
	_, err = h.DB.Exec(`
		INSERT INTO notifications (id, user_id, type, payload, is_read, created_at)
		VALUES (?, ?, ?, ?, 0, ?)
	`, id, userID, notificationType, payloadJSON, time.Now().UTC())
	if err == nil && h.Hub != nil {
		h.Hub.SendToUser(userID, ws.EncodeEnvelope("notification", models.Notification{
			ID: id, UserID: userID, Type: notificationType, Payload: payloadJSON, CreatedAt: time.Now().UTC(),
		}))
	}
	return err
}

func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}

	rows, err := h.DB.Query(`
		SELECT id, user_id, type, payload, is_read, created_at
		FROM notifications
		WHERE user_id = ?
		ORDER BY created_at DESC
	`, user.ID)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load notifications")
		return
	}
	defer rows.Close()

	notifications := make([]models.Notification, 0)
	for rows.Next() {
		var n models.Notification
		var read int
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Payload, &read, &n.CreatedAt); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to read notifications")
			return
		}
		n.IsRead = read != 0
		notifications = append(notifications, n)
	}
	if err := rows.Err(); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to read notifications")
		return
	}

	person3JSON(w, http.StatusOK, map[string]any{"notifications": notifications})
}

func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		person3Error(w, http.StatusBadRequest, "notification id is required")
		return
	}

	result, err := h.DB.Exec(`
		UPDATE notifications
		SET is_read = 1
		WHERE id = ? AND user_id = ?
	`, id, user.ID)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to mark notification as read")
		return
	}
	count, err := result.RowsAffected()
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to update notification")
		return
	}
	if count == 0 {
		person3Error(w, http.StatusNotFound, "notification not found")
		return
	}
	person3JSON(w, http.StatusOK, map[string]bool{"success": true})
}

func (h *NotificationHandler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	_, err = h.DB.Exec(`
		UPDATE notifications
		SET is_read = 1
		WHERE user_id = ? AND is_read = 0
	`, user.ID)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to mark notifications as read")
		return
	}
	person3JSON(w, http.StatusOK, map[string]bool{"success": true})
}
