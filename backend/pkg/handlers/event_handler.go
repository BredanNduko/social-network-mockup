package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/auth"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/models"
)

type EventHandler struct {
	DB            *sql.DB
	Notifications *NotificationHandler
}

func NewEventHandler(db *sql.DB, notifications *NotificationHandler) *EventHandler {
	return &EventHandler{DB: db, Notifications: notifications}
}

type eventRequest struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	EventTime   time.Time `json:"event_time"`
}

func (h *EventHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	groupID := strings.TrimSpace(r.PathValue("id"))
	if groupID == "" || !h.isMember(groupID, fmt.Sprint(user.ID)) {
		person3Error(w, http.StatusForbidden, "group membership required")
		return
	}

	var request eventRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		person3Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	request.Title = strings.TrimSpace(request.Title)
	request.Description = strings.TrimSpace(request.Description)
	if request.Title == "" || request.Description == "" || request.EventTime.IsZero() {
		person3Error(w, http.StatusBadRequest, "title, description and event_time are required")
		return
	}
	if len([]rune(request.Title)) > 150 || len([]rune(request.Description)) > 2000 {
		person3Error(w, http.StatusBadRequest, "title or description is too long")
		return
	}

	id, err := newPerson3ID()
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to generate event id")
		return
	}
	now := time.Now().UTC()
	_, err = h.DB.Exec(`
		INSERT INTO events (id, group_id, title, description, event_time, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, groupID, request.Title, request.Description, request.EventTime, fmt.Sprint(user.ID), now)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to create event")
		return
	}

	h.notifyGroupAboutEvent(groupID, fmt.Sprint(user.ID), id)
	person3JSON(w, http.StatusCreated, models.Event{
		ID: id, GroupID: groupID, Title: request.Title, Description: request.Description,
		EventTime: request.EventTime, CreatedBy: fmt.Sprint(user.ID), CreatedAt: now,
	})
}

func (h *EventHandler) List(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	groupID := strings.TrimSpace(r.PathValue("id"))
	if groupID == "" || !h.isMember(groupID, fmt.Sprint(user.ID)) {
		person3Error(w, http.StatusForbidden, "group membership required")
		return
	}

	rows, err := h.DB.Query(`
		SELECT e.id, e.group_id, e.title, e.description, e.event_time, e.created_by, e.created_at,
		       COALESCE(er.response, ''),
		       (SELECT COUNT(*) FROM event_responses going WHERE going.event_id = e.id AND going.response = 'going')
		FROM events e
		LEFT JOIN event_responses er ON er.event_id = e.id AND er.user_id = ?
		WHERE e.group_id = ?
		ORDER BY e.event_time ASC`, fmt.Sprint(user.ID), groupID)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load events")
		return
	}
	defer rows.Close()

	events := make([]models.Event, 0)
	for rows.Next() {
		var event models.Event
		var response string
		if err := rows.Scan(&event.ID, &event.GroupID, &event.Title, &event.Description, &event.EventTime, &event.CreatedBy, &event.CreatedAt, &response, &event.GoingCount); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to read events")
			return
		}
		if response != "" {
			event.UserResponse = response
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to read events")
		return
	}
	person3JSON(w, http.StatusOK, map[string]any{"events": events})
}

func (h *EventHandler) RSVP(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	eventID := strings.TrimSpace(r.PathValue("id"))
	if eventID == "" {
		person3Error(w, http.StatusBadRequest, "event id is required")
		return
	}
	var request struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || (request.Response != "going" && request.Response != "not_going") {
		person3Error(w, http.StatusBadRequest, "response must be going or not_going")
		return
	}

	var groupID string
	if err := h.DB.QueryRow(`SELECT group_id FROM events WHERE id = ?`, eventID).Scan(&groupID); err == sql.ErrNoRows {
		person3Error(w, http.StatusNotFound, "event not found")
		return
	} else if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load event")
		return
	}
	if !h.isMember(groupID, fmt.Sprint(user.ID)) {
		person3Error(w, http.StatusForbidden, "group membership required")
		return
	}

	_, err = h.DB.Exec(`
		INSERT INTO event_responses (event_id, user_id, response)
		VALUES (?, ?, ?)
		ON CONFLICT(event_id, user_id) DO UPDATE SET response = excluded.response`,
		eventID, fmt.Sprint(user.ID), request.Response)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to save event response")
		return
	}
	person3JSON(w, http.StatusOK, map[string]string{"response": request.Response})
}

func (h *EventHandler) notifyGroupAboutEvent(groupID, creatorID, eventID string) {
	if h.Notifications == nil {
		return
	}
	rows, err := h.DB.Query(`SELECT user_id FROM group_members WHERE group_id = ? AND user_id <> ?`, groupID, creatorID)
	if err != nil {
		logNotifyError("event_creation", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			logNotifyError("event_creation", err)
			continue
		}
		if err := h.Notifications.CreateNotification(userID, "group_event", map[string]string{
			"group_id": groupID, "event_id": eventID,
		}); err != nil {
			logNotifyError("event_creation", err)
		}
	}
	if err := rows.Err(); err != nil {
		logNotifyError("event_creation", err)
	}
}

func (h *EventHandler) isMember(groupID, userID string) bool {
	var exists bool
	return h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ?)`, groupID, userID).Scan(&exists) == nil && exists
}
