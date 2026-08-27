package models

import "time"

// User represents an application user and mirrors the `users` table.
type User struct {
	ID           int64     `json:"id,string"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Nickname     string    `json:"nickname,omitempty"`
	DateOfBirth  time.Time `json:"date_of_birth"`
	AvatarPath   string    `json:"avatar_path,omitempty"`
	AboutMe      string    `json:"about_me,omitempty"`
	IsPrivate    bool      `json:"is_private"`
	IsPublic     bool      `json:"is_public"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// PublicProfile is the subset of a user's fields that's safe to expose to
// viewers who are not the owner and not an accepted follower of a private
// profile.
type PublicProfile struct {
	ID         int64  `json:"id,string"`
	Username   string `json:"username"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Nickname   string `json:"nickname,omitempty"`
	AvatarPath string `json:"avatar_path,omitempty"`
	IsPrivate  bool   `json:"is_private"`
	IsPublic   bool   `json:"is_public"`
}

// FullProfile extends PublicProfile with details only visible to the
// profile owner or an accepted follower of a private profile.
type FullProfile struct {
	PublicProfile
	Email            string          `json:"email"`
	AboutMe          string          `json:"about_me,omitempty"`
	DateOfBirth      time.Time       `json:"date_of_birth"`
	CreatedAt        time.Time       `json:"created_at"`
	Followers        []PublicProfile `json:"followers,omitempty"`
	Following        []PublicProfile `json:"following,omitempty"`
	PendingFollowers []PublicProfile `json:"pending_followers,omitempty"`
	Posts            []Post          `json:"posts,omitempty"`
}

// ToPublicProfile projects a User down to the fields safe for any viewer.
func (u *User) ToPublicProfile() PublicProfile {
	return PublicProfile{
		ID:         u.ID,
		Username:   u.Username,
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		Nickname:   u.Nickname,
		AvatarPath: u.AvatarPath,
		IsPrivate:  u.IsPrivate,
		IsPublic:   u.IsPublic,
	}
}

// ToFullProfile projects a User to the fields visible to the owner or an
// accepted follower.
func (u *User) ToFullProfile() FullProfile {
	return FullProfile{
		PublicProfile: u.ToPublicProfile(),
		Email:         u.Email,
		AboutMe:       u.AboutMe,
		DateOfBirth:   u.DateOfBirth,
		CreatedAt:     u.CreatedAt,
	}
}
