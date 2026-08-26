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

func (h *EventHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	groupID, err := person3PathID(r.URL.Path, "/groups/")
	if err != nil || !h.isMember(groupID, fmt.Sprint(user.ID)) {
		person3Error(w, http.StatusForbidden, "group membership required")
		return
	}
	var request struct {
		Title       string    `json:"title"`
		Description string    `json:"description"`
		EventTime   time.Time `json:"event_time"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || strings.TrimSpace(request.Title) == "" || request.EventTime.IsZero() {
		person3Error(w, http.StatusBadRequest, "title and event_time are required")
		return
	}
	id, err := newPerson3ID()
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to generate event id")
		return
	}
	now := time.Now().UTC()
	_, err = h.DB.Exec(`INSERT INTO events (id, group_id, title, description, event_time, created_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`, id, groupID, strings.TrimSpace(request.Title), strings.TrimSpace(request.Description), request.EventTime, user.ID, now)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to create event")
		return
	}
	person3JSON(w, http.StatusCreated, models.Event{ID: id, GroupID: groupID, Title: strings.TrimSpace(request.Title), Description: strings.TrimSpace(request.Description), EventTime: request.EventTime, CreatedBy: fmt.Sprint(user.ID), CreatedAt: now})
}

func (h *EventHandler) List(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	groupID, err := person3PathID(r.URL.Path, "/groups/")
	if err != nil || !h.isMember(groupID, fmt.Sprint(user.ID)) {
		person3Error(w, http.StatusForbidden, "group membership required")
		return
	}
	rows, err := h.DB.Query(`SELECT id, group_id, title, description, event_time, created_by, created_at FROM events WHERE group_id = ? ORDER BY event_time ASC`, groupID)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to load events")
		return
	}
	defer rows.Close()
	events := make([]models.Event, 0)
	for rows.Next() {
		var event models.Event
		if err := rows.Scan(&event.ID, &event.GroupID, &event.Title, &event.Description, &event.EventTime, &event.CreatedBy, &event.CreatedAt); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to read events")
			return
		}
		events = append(events, event)
	}
	person3JSON(w, http.StatusOK, map[string]any{"events": events})
}

func (h *EventHandler) RSVP(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromRequest(r)
	if err != nil {
		person3Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	eventID, err := person3PathID(r.URL.Path, "/events/")
	if err != nil {
		person3Error(w, http.StatusBadRequest, "event id is required")
		return
	}
	var request struct { Response string `json:"response"` }
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || (request.Response != "going" && request.Response != "not_going") {
		person3Error(w, http.StatusBadRequest, "response must be going or not_going")
		return
	}
	var groupID string
	if err := h.DB.QueryRow(`SELECT group_id FROM events WHERE id = ?`, eventID).Scan(&groupID); err == sql.ErrNoRows {
		person3Error(w, http.StatusNotFound, "event not found")
		return
	}
	if !h.isMember(groupID, fmt.Sprint(user.ID)) {
		person3Error(w, http.StatusForbidden, "group membership required")
		return
	}
	_, err = h.DB.Exec(`INSERT INTO event_responses (event_id, user_id, response) VALUES (?, ?, ?) ON CONFLICT(event_id, user_id) DO UPDATE SET response = excluded.response`, eventID, user.ID, request.Response)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to save event response")
		return
	}
	person3JSON(w, http.StatusOK, map[string]string{"response": request.Response})
}

func (h *EventHandler) isMember(groupID, userID string) bool {
	var exists bool
	return h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ?)`, groupID, userID).Scan(&exists) == nil && exists
}
