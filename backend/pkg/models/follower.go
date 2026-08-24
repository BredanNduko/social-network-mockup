package models

// Follower is the relationship between two users.
type Follower struct {
	FollowerID string `json:"follower_id"`
	FolloweeID string `json:"followee_id"`
	Status     string `json:"status"`
}

// Person2: Follower struct matching 000003_create_followers_table
