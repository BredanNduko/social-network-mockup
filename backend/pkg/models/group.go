package models

import "time"

type Group struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	ImagePath   string    `json:"image_path,omitempty"`
	Privacy     string    `json:"privacy"`
	CreatorID   string    `json:"creator_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type GroupMember struct {
	GroupID  string         `json:"group_id"`
	UserID   string         `json:"user_id"`
	Role     string         `json:"role"`
	JoinedAt time.Time      `json:"joined_at"`
	User     *PublicProfile `json:"user,omitempty"`
}

type GroupInvitation struct {
	ID            string    `json:"id"`
	GroupID       string    `json:"group_id"`
	InvitedBy     string    `json:"invited_by"`
	InvitedUserID string    `json:"invited_user_id"`
	Type          string    `json:"type"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	GroupTitle    string    `json:"group_title,omitempty"`
	ActorName     string    `json:"actor_name,omitempty"`
}
