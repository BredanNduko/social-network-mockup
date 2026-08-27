package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/middleware"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/models"
)

// UserHandler exposes profile-related endpoints.
type UserHandler struct {
	DB *sql.DB
}

// Search returns the small identity projection needed when inviting users.
func (h *UserHandler) Search(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		person3JSON(w, http.StatusOK, map[string]any{"users": []models.PublicProfile{}})
		return
	}
	like := "%" + query + "%"
	rows, err := h.DB.Query(`
		SELECT id, COALESCE(nickname, ''), first_name, last_name, COALESCE(avatar_path, ''), is_public
		FROM users
		WHERE first_name LIKE ? OR last_name LIKE ? OR COALESCE(nickname, '') LIKE ?
		ORDER BY first_name, last_name
		LIMIT 25`, like, like, like)
	if err != nil {
		person3Error(w, http.StatusInternalServerError, "failed to search users")
		return
	}
	defer rows.Close()
	users := make([]models.PublicProfile, 0)
	for rows.Next() {
		var user models.PublicProfile
		if err := rows.Scan(&user.ID, &user.Nickname, &user.FirstName, &user.LastName, &user.AvatarPath, &user.IsPublic); err != nil {
			person3Error(w, http.StatusInternalServerError, "failed to read users")
			return
		}
		user.IsPrivate = !user.IsPublic
		users = append(users, user)
	}
	person3JSON(w, http.StatusOK, map[string]any{"users": users})
}

func NewUserHandler(db *sql.DB) *UserHandler {
	return &UserHandler{DB: db}
}

// GetProfile handles GET /profile/{id}.
//
// Visibility rules:
//   - The owner always sees their own full profile.
//   - Public profiles are visible in full to anyone.
//   - Private profiles are visible in full only to the owner and accepted
//     followers; everyone else gets the public subset plus the viewer's
//     current follow state, so the client can render the right
//     follow/request/pending button.
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middleware.UserIDFromContext(r.Context())

	targetID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	user, err := getUserByID(r.Context(), h.DB, targetID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		httpError(w, http.StatusNotFound, "user not found")
		return
	case err != nil:
		httpError(w, http.StatusInternalServerError, "failed to load profile")
		return
	}

	isOwner := viewerID != 0 && viewerID == user.ID
	if isOwner || !user.IsPrivate {
		profile, err := h.fullProfile(r, user)
		if err != nil {
			httpError(w, http.StatusInternalServerError, "failed to load profile activity")
			return
		}
		writeJSON(w, http.StatusOK, profile)
		return
	}

	accepted, err := isAcceptedFollower(r.Context(), h.DB, viewerID, user.ID)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to resolve follow state")
		return
	}
	if accepted {
		profile, err := h.fullProfile(r, user)
		if err != nil {
			httpError(w, http.StatusInternalServerError, "failed to load profile activity")
			return
		}
		writeJSON(w, http.StatusOK, profile)
		return
	}

	followState, err := followStatusBetween(r.Context(), h.DB, viewerID, user.ID)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to resolve follow state")
		return
	}

	resp := struct {
		models.PublicProfile
		FollowState string `json:"follow_state"` // "" | "pending" | "accepted"
	}{
		PublicProfile: user.ToPublicProfile(),
		FollowState:   followState,
	}
	writeJSON(w, http.StatusOK, resp)
}

// UpdateVisibility handles PATCH /profile/visibility, toggling the caller's
// own profile between public and private. Existing pending follow requests
// are left untouched: switching to public does not auto-accept them,
// switching to private does not clear them.
func (h *UserHandler) UpdateVisibility(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	var body struct {
		IsPublic *bool `json:"is_public"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if body.IsPublic == nil {
		httpError(w, http.StatusBadRequest, "is_public is required")
		return
	}
	_, err := h.DB.ExecContext(r.Context(),
		`UPDATE users SET is_public = ? WHERE id = ?`,
		*body.IsPublic, userID,
	)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to update visibility")
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"is_public": *body.IsPublic})
}

func getUserByID(ctx context.Context, db *sql.DB, id int64) (*models.User, error) {
	var u models.User
	var dateOfBirth string
	err := db.QueryRowContext(ctx, `
		SELECT id, email, COALESCE(nickname, ''), first_name, last_name, dob,
		       COALESCE(avatar_path, ''), COALESCE(about_me, ''), is_public,
		       created_at
		  FROM users
		 WHERE id = ?`, id,
	).Scan(
		&u.ID, &u.Email, &u.Nickname, &u.FirstName, &u.LastName, &dateOfBirth,
		&u.AvatarPath, &u.AboutMe, &u.IsPublic, &u.CreatedAt,
	)
	if err != nil {
		u.IsPrivate = !u.IsPublic
		return nil, err
	}
	u.DateOfBirth, _ = time.Parse("2006-01-02", dateOfBirth)
	u.IsPrivate = !u.IsPublic
	return &u, nil
}

func (h *UserHandler) fullProfile(r *http.Request, user *models.User) (models.FullProfile, error) {
	profile := user.ToFullProfile()
	profile.Followers = make([]models.PublicProfile, 0)
	profile.Following = make([]models.PublicProfile, 0)
	profile.Posts = make([]models.Post, 0)
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT u.id, COALESCE(u.nickname, ''), u.first_name, u.last_name,
		       COALESCE(u.avatar_path, ''), u.is_public
		FROM users u JOIN followers f ON f.follower_id = u.id
		WHERE f.followee_id = ? AND f.status = 'accepted'
		ORDER BY u.first_name, u.last_name`, user.ID)
	if err != nil {
		return profile, err
	}
	defer rows.Close()
	for rows.Next() {
		var follower models.PublicProfile
		if err := rows.Scan(&follower.ID, &follower.Nickname, &follower.FirstName, &follower.LastName, &follower.AvatarPath, &follower.IsPublic); err != nil {
			return profile, err
		}
		follower.IsPrivate = !follower.IsPublic
		profile.Followers = append(profile.Followers, follower)
	}
	rows.Close()
	rows, err = h.DB.QueryContext(r.Context(), `
		SELECT u.id, COALESCE(u.nickname, ''), u.first_name, u.last_name,
		       COALESCE(u.avatar_path, ''), u.is_public
		FROM users u JOIN followers f ON f.followee_id = u.id
		WHERE f.follower_id = ? AND f.status = 'accepted'
		ORDER BY u.first_name, u.last_name`, user.ID)
	if err != nil {
		return profile, err
	}
	defer rows.Close()
	for rows.Next() {
		var following models.PublicProfile
		if err := rows.Scan(&following.ID, &following.Nickname, &following.FirstName, &following.LastName, &following.AvatarPath, &following.IsPublic); err != nil {
			return profile, err
		}
		following.IsPrivate = !following.IsPublic
		profile.Following = append(profile.Following, following)
	}
	rows.Close()
	rows, err = h.DB.QueryContext(r.Context(), `SELECT id, author_id, COALESCE(group_id, ''), content, COALESCE(image_path, ''), privacy, created_at FROM posts WHERE author_id = ? ORDER BY created_at DESC`, user.ID)
	if err != nil {
		return profile, err
	}
	defer rows.Close()
	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.AuthorID, &post.GroupID, &post.Content, &post.ImagePath, &post.Privacy, &post.CreatedAt); err != nil {
			return profile, err
		}
		post.Author = publicProfilePointer(user)
		profile.Posts = append(profile.Posts, post)
	}
	return profile, rows.Err()
}

// isAcceptedFollower reports whether followerID has an accepted follow of
// followeeID. A zero followerID (anonymous viewer) is never an accepted
// follower.
func isAcceptedFollower(ctx context.Context, db *sql.DB, followerID, followeeID int64) (bool, error) {
	if followerID == 0 {
		return false, nil
	}
	var exists bool
	err := db.QueryRowContext(ctx, `
		SELECT EXISTS(
		  SELECT 1 FROM followers
		   WHERE follower_id = ? AND followee_id = ? AND status = 'accepted'
		)`, followerID, followeeID,
	).Scan(&exists)
	return exists, err
}

// followStatusBetween returns the raw follow status ("pending"/"accepted")
// from followerID to followeeID, or "" if no relationship exists.
func followStatusBetween(ctx context.Context, db *sql.DB, followerID, followeeID int64) (string, error) {
	if followerID == 0 {
		return "", nil
	}
	var status string
	err := db.QueryRowContext(ctx,
		`SELECT status FROM followers WHERE follower_id = ? AND followee_id = ?`,
		followerID, followeeID,
	).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return status, err
}
