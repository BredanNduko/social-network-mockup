package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/middleware"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/models"
)

// Notifier is the subset of Person 3's notification package this handler
// depends on. Depending on this small local interface instead of importing
// the concrete notification package directly keeps the handler decoupled
// and easy to unit test with a fake.
type Notifier interface {
	CreateNotification(userID, notificationType string, payload any) error
}

// FollowHandler exposes follow/unfollow and follow-request endpoints.
type FollowHandler struct {
	DB       *sql.DB
	Notifier Notifier // may be nil in tests; notifications are best-effort
}

func NewFollowHandler(db *sql.DB, notifier Notifier) *FollowHandler {
	return &FollowHandler{DB: db, Notifier: notifier}
}

// Follow handles POST /follow/{id}. If the target profile is public, the
// follow is created already accepted. If it's private, a pending request
// is created instead and the target is notified.
func (h *FollowHandler) Follow(w http.ResponseWriter, r *http.Request) {
	followerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	followeeID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	if followeeID == followerID {
		httpError(w, http.StatusBadRequest, "cannot follow yourself")
		return
	}

	var isPublic bool
	err = h.DB.QueryRowContext(r.Context(),
		`SELECT is_public FROM users WHERE id = ?`, followeeID,
	).Scan(&isPublic)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		httpError(w, http.StatusNotFound, "user not found")
		return
	case err != nil:
		httpError(w, http.StatusInternalServerError, "failed to load target user")
		return
	}

	status := models.FollowStatusAccepted
	if !isPublic {
		status = models.FollowStatusPending
	}

	res, err := h.DB.ExecContext(r.Context(), `
		INSERT INTO followers (follower_id, followee_id, status)
		VALUES (?, ?, ?)
		ON CONFLICT(follower_id, followee_id) DO NOTHING`,
		followerID, followeeID, status,
	)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to create follow relationship")
		return
	}

	if n, _ := res.RowsAffected(); n == 0 {
		// Relationship already existed; report its current status rather
		// than silently pretending to have just created it.
		existing, err := followStatusBetween(r.Context(), h.DB, followerID, followeeID)
		if err != nil {
			httpError(w, http.StatusInternalServerError, "failed to load follow state")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": existing})
		return
	}

	if status == models.FollowStatusPending && h.Notifier != nil {
		if err := h.Notifier.CreateNotification(strconv.FormatInt(followeeID, 10), "follow_request", map[string]string{
			"from_user_id": strconv.FormatInt(followerID, 10),
		}); err != nil {
			// A notification failure shouldn't undo the follow request.
			logNotifyError("follow_request", err)
		}
	}

	writeJSON(w, http.StatusCreated, map[string]string{"status": string(status)})
}

// Accept handles POST /follow/{id}/accept, where {id} is the ID of the
// follower whose pending request the caller is accepting.
func (h *FollowHandler) Accept(w http.ResponseWriter, r *http.Request) {
	h.respondToRequest(w, r, models.FollowStatusAccepted)
}

// Decline handles POST /follow/{id}/decline, deleting the pending request
// outright (declined requests aren't kept around).
func (h *FollowHandler) Decline(w http.ResponseWriter, r *http.Request) {
	h.respondToRequest(w, r, "")
}

func (h *FollowHandler) respondToRequest(w http.ResponseWriter, r *http.Request, newStatus models.FollowStatus) {
	followeeID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	followerID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	if newStatus == "" {
		res, err := h.DB.ExecContext(r.Context(),
			`DELETE FROM followers WHERE follower_id = ? AND followee_id = ? AND status = 'pending'`,
			followerID, followeeID,
		)
		if err != nil {
			httpError(w, http.StatusInternalServerError, "failed to decline follow request")
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			httpError(w, http.StatusNotFound, "no pending request from this user")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "declined"})
		return
	}

	res, err := h.DB.ExecContext(r.Context(),
		`UPDATE followers SET status = ? WHERE follower_id = ? AND followee_id = ? AND status = 'pending'`,
		newStatus, followerID, followeeID,
	)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to accept follow request")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpError(w, http.StatusNotFound, "no pending request from this user")
		return
	}

	if h.Notifier != nil {
		if err := h.Notifier.CreateNotification(strconv.FormatInt(followerID, 10), "follow_accepted", map[string]string{
			"from_user_id": strconv.FormatInt(followeeID, 10),
		}); err != nil {
			logNotifyError("follow_accepted", err)
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": string(newStatus)})
}

// Unfollow handles DELETE /follow/{id}, removing any relationship (pending
// or accepted) the caller initiated toward the target.
func (h *FollowHandler) Unfollow(w http.ResponseWriter, r *http.Request) {
	followerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	followeeID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	_, err = h.DB.ExecContext(r.Context(),
		`DELETE FROM followers WHERE follower_id = ? AND followee_id = ?`,
		followerID, followeeID,
	)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to unfollow")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
