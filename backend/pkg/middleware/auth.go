// Package middleware provides request-scoped auth helpers used across handlers.
package middleware

import "context"

type contextKey int

const userIDContextKey contextKey = iota

func UserIDFromContext(ctx context.Context) (id int64, ok bool) {
	id, ok = ctx.Value(userIDContextKey).(int64)
	return id, ok
}

func WithUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, userIDContextKey, userID)
}
