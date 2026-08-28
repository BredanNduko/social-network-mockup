package models

import "time"

type Event struct {
	ID           string    `json:"id"`
	GroupID      string    `json:"group_id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	EventTime    time.Time `json:"event_time"`
	CreatedBy    string    `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
	UserResponse string    `json:"user_response,omitempty"`
	GoingCount   int       `json:"going_count"`
}

type EventResponse struct {
	EventID  string `json:"event_id"`
	UserID   string `json:"user_id"`
	Response string `json:"response"`
}
