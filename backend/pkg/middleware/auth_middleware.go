package middleware

import (
	"net/http"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/auth"
)

func RequireAuth(sessions *auth.SessionManager, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions || r.URL.Path == "/api/register" || r.URL.Path == "/api/login" || r.URL.Path == "/api/logout" {
			next.ServeHTTP(w, r)
			return
		}
		user, err := sessions.UserFromRequest(r)
		if err != nil {
			http.Error(w, `{"error":{"code":"unauthorized","message":"authentication required"}}`, http.StatusUnauthorized)
			return
		}
		r = auth.WithUser(r, user)
		r = r.WithContext(WithUserID(r.Context(), user.ID))
		next.ServeHTTP(w, r)
	})
}

// Person1: require-login check, 401 on missing/invalid session
