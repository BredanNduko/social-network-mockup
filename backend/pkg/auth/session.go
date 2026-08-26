package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/models"
)

const CookieName = "social_network_session"

var ErrUnauthenticated = errors.New("authentication required")

type SessionManager struct {
	DB     *sql.DB
	Secret string
}

func NewSessionManager(db *sql.DB, secret string) *SessionManager {
	return &SessionManager{DB: db, Secret: secret}
}

func (s *SessionManager) Create(userID string, w http.ResponseWriter) error {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return err
	}
	token := hex.EncodeToString(tokenBytes)
	expires := time.Now().UTC().Add(7 * 24 * time.Hour)
	if _, err := s.DB.Exec(`INSERT INTO sessions (session_token, user_id, expires_at) VALUES (?, ?, ?)`, token, userID, expires); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: expires})
	return nil
}

func (s *SessionManager) UserFromRequest(r *http.Request) (*models.User, error) {
	cookie, err := r.Cookie(CookieName)
	if err != nil || cookie.Value == "" {
		return nil, ErrUnauthenticated
	}
	var user models.User
	var public int
	var dateOfBirth string
	err = s.DB.QueryRow(`SELECT u.id, u.email, u.first_name, u.last_name, u.dob, COALESCE(u.avatar_path, ''), COALESCE(u.nickname, ''), COALESCE(u.about_me, ''), u.is_public, u.created_at
		FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.session_token = ? AND s.expires_at > ?`, cookie.Value, time.Now().UTC()).Scan(
		&user.ID, &user.Email, &user.FirstName, &user.LastName, &dateOfBirth, &user.AvatarPath, &user.Nickname, &user.AboutMe, &public, &user.CreatedAt)
	if err != nil {
		return nil, ErrUnauthenticated
	}
	user.DateOfBirth, _ = time.Parse("2006-01-02", dateOfBirth)
	user.IsPublic = public != 0
	user.IsPrivate = !user.IsPublic
	return &user, nil
}

func (s *SessionManager) Destroy(w http.ResponseWriter, r *http.Request) error {
	cookie, err := r.Cookie(CookieName)
	if err == nil && cookie.Value != "" {
		if _, err = s.DB.Exec(`DELETE FROM sessions WHERE session_token = ?`, cookie.Value); err != nil {
			return err
		}
	}
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "", Path: "/", HttpOnly: true, MaxAge: -1, SameSite: http.SameSiteLaxMode})
	return nil
}

func GetUserFromRequest(r *http.Request) (*models.User, error) {
	user, ok := r.Context().Value(userContextKey{}).(*models.User)
	if !ok {
		return nil, ErrUnauthenticated
	}
	return user, nil
}

type userContextKey struct{}

func WithUser(r *http.Request, user *models.User) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), userContextKey{}, user))
}
