package models

import "time"

// FollowStatus is the lifecycle state of a follow relationship/request.
type FollowStatus string

const (
	FollowStatusPending  FollowStatus = "pending"
	FollowStatusAccepted FollowStatus = "accepted"
)

// Valid reports whether s is one of the known follow statuses.
func (s FollowStatus) Valid() bool {
	switch s {
	case FollowStatusPending, FollowStatusAccepted:
		return true
	default:
		return false
	}
}

// Follower represents a directed follow relationship (or pending request)
// between two users: FollowerID follows (or wants to follow) FolloweeID.
type Follower struct {
	ID         int64        `json:"id"`
	FollowerID int64        `json:"follower_id"`
	FolloweeID int64        `json:"followee_id"`
	Status     FollowStatus `json:"status"`
	CreatedAt  time.Time    `json:"created_at"`
}
