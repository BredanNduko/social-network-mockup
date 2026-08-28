package models

import "time"

// PostPrivacy controls who can see a post.
type PostPrivacy string

const (
	// PostPrivacyPublic posts are visible to anyone.
	PostPrivacyPublic PostPrivacy = "public"
	// PostPrivacyAlmostPrivate posts are visible to the author's accepted
	// followers only.
	PostPrivacyAlmostPrivate PostPrivacy = "almost_private"
	// PostPrivacyPrivate posts are visible only to the users explicitly
	// listed in the post_audience join table.
	PostPrivacyPrivate PostPrivacy = "private"
)

// Valid reports whether p is one of the known privacy levels.
func (p PostPrivacy) Valid() bool {
	switch p {
	case PostPrivacyPublic, PostPrivacyAlmostPrivate, PostPrivacyPrivate:
		return true
	default:
		return false
	}
}

// Post represents a single feed post.
type Post struct {
	ID            int64          `json:"id"`
	AuthorID      int64          `json:"author_id"`
	Author        *PublicProfile `json:"author,omitempty"`
	GroupID       string         `json:"group_id,omitempty"`
	Content       string         `json:"content"`
	ImagePath     string         `json:"image_path,omitempty"`
	Privacy       PostPrivacy    `json:"privacy"`
	CreatedAt     time.Time      `json:"created_at"`
	ReactionCount int            `json:"reaction_count"`
	UserReacted   bool           `json:"user_reacted"`
	CommentCount  int            `json:"comment_count"`

	// Audience is only populated by handlers when Privacy == private and
	// the requester is entitled to see the full audience list (e.g. the
	// author, right after creating the post).
	Audience []int64 `json:"audience,omitempty"`
}

// PostAudience is a row in the post <-> allowed_user join table. It's only
// ever used when a post's Privacy is PostPrivacyPrivate.
type PostAudience struct {
	PostID        int64 `json:"post_id"`
	AllowedUserID int64 `json:"allowed_user_id"`
}

// Comment represents a comment on a post.
type Comment struct {
	ID        int64          `json:"id"`
	PostID    int64          `json:"post_id"`
	AuthorID  int64          `json:"author_id"`
	Author    *PublicProfile `json:"author,omitempty"`
	Content   string         `json:"content"`
	ImagePath string         `json:"image_path,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}
