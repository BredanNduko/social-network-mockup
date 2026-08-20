// Package middleware provides request-scoped auth helpers used across
// handlers.
//
// NOTE: this file is a minimal placeholder so the handlers in this codebase
// compile and are independently testable. If Person 1's session/auth
// middleware already exposes an equivalent "current user" accessor, wire
// that one in here (or delete this file and repoint the imports) so there's
// a single source of truth for how the authenticated user ID gets into the
// request context.
package middleware

import (
	"context"
	"net/http"
)

type contextKey int

const userIDContextKey contextKey = iota

// UserIDFromContext extracts the authenticated user's ID from ctx, as set
// by the session/auth middleware for the current request. ok is false for
// anonymous requests.
func UserIDFromContext(ctx context.Context) (id int64, ok bool) {
	id, ok = ctx.Value(userIDContextKey).(int64)
	return id, ok
}

// WithUserID returns a copy of ctx carrying the given authenticated user
// ID. The real auth middleware should call this once it has validated the
// caller's session/token.
func WithUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, userIDContextKey, userID)
}

// RequireAuth rejects requests that don't carry an authenticated user
// before they reach the wrapped handler.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserIDFromContext(r.Context()); !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"authentication required"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}
