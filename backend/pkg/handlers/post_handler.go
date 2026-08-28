package handlers

import (
	"context"
	"database/sql"
	"errors"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
	"strings"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/middleware"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/models"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/utils"
)

const maxFeedPageSize = 50

// PostHandler exposes post creation and retrieval endpoints.
type PostHandler struct {
	DB *sql.DB
}

func NewPostHandler(db *sql.DB) *PostHandler {
	return &PostHandler{DB: db}
}

func (h *PostHandler) ReactionState(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	postID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpError(w, http.StatusBadRequest, "invalid post id")
		return
	}
	post, err := getPostByID(r.Context(), h.DB, postID)
	if errors.Is(err, sql.ErrNoRows) {
		httpError(w, http.StatusNotFound, "post not found")
		return
	}
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to load post")
		return
	}
	visible, err := canViewPost(r.Context(), h.DB, viewerID, post)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to resolve post visibility")
		return
	}
	if !visible {
		httpError(w, http.StatusNotFound, "post not found")
		return
	}
	var count int
	var reacted bool
	if err := h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM post_reactions WHERE post_id = ?`, postID).Scan(&count); err != nil {
		httpError(w, http.StatusInternalServerError, "failed to load reactions")
		return
	}
	if err := h.DB.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM post_reactions WHERE post_id = ? AND user_id = ?)`, postID, viewerID).Scan(&reacted); err != nil {
		httpError(w, http.StatusInternalServerError, "failed to load reaction state")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reaction_count": count, "user_reacted": reacted})
}

func (h *PostHandler) React(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	postID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpError(w, http.StatusBadRequest, "invalid post id")
		return
	}
	post, err := getPostByID(r.Context(), h.DB, postID)
	if errors.Is(err, sql.ErrNoRows) {
		httpError(w, http.StatusNotFound, "post not found")
		return
	}
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to load post")
		return
	}
	visible, err := canViewPost(r.Context(), h.DB, viewerID, post)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to resolve post visibility")
		return
	}
	if !visible {
		httpError(w, http.StatusNotFound, "post not found")
		return
	}
	if _, err := h.DB.ExecContext(r.Context(), `INSERT OR IGNORE INTO post_reactions (post_id, user_id, reaction) VALUES (?, ?, 'like')`, postID, viewerID); err != nil {
		httpError(w, http.StatusInternalServerError, "failed to react to post")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user_reacted": true})
}

func (h *PostHandler) Unreact(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	postID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpError(w, http.StatusBadRequest, "invalid post id")
		return
	}
	if _, err := h.DB.ExecContext(r.Context(), `DELETE FROM post_reactions WHERE post_id = ? AND user_id = ?`, postID, viewerID); err != nil {
		httpError(w, http.StatusInternalServerError, "failed to remove reaction")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user_reacted": false})
}

// CreatePost handles POST /posts. It expects a multipart form with fields:
//
//	content   string, required unless an image is attached
//	privacy   "public" | "almost_private" | "private"
//	audience  repeated user IDs; required (and only used) when privacy=private
//	image     optional file: jpeg/png/gif
func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		httpError(w, http.StatusBadRequest, "invalid form data")
		return
	}

	content := strings.TrimSpace(r.FormValue("content"))
	groupID := strings.TrimSpace(r.FormValue("group_id"))
	privacy := models.PostPrivacy(strings.TrimSpace(r.FormValue("privacy")))
	if groupID != "" {
		if !isGroupMember(r.Context(), h.DB, groupID, authorID) {
			httpError(w, http.StatusForbidden, "group membership required")
			return
		}
		privacy = models.PostPrivacyPublic
	}
	if !privacy.Valid() {
		httpError(w, http.StatusBadRequest, "privacy must be one of: public, almost_private, private")
		return
	}

	var audience []int64
	if privacy == models.PostPrivacyPrivate {
		raw := r.MultipartForm.Value["audience"]
		if len(raw) == 0 {
			httpError(w, http.StatusBadRequest, "audience is required when privacy is private")
			return
		}
		seen := make(map[int64]struct{}, len(raw))
		for _, value := range raw {
			id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
			if err != nil || id <= 0 {
				httpError(w, http.StatusBadRequest, "invalid audience user id")
				return
			}
			if _, exists := seen[id]; exists {
				continue
			}
			var follows int
			err = h.DB.QueryRowContext(r.Context(), `
				SELECT COUNT(*) FROM followers
				WHERE follower_id = ? AND followee_id = ? AND status = 'accepted'`, id, authorID).Scan(&follows)
			if err != nil {
				httpError(w, http.StatusInternalServerError, "failed to validate post audience")
				return
			}
			if follows == 0 {
				httpError(w, http.StatusBadRequest, "private post audience must contain your followers")
				return
			}
			seen[id] = struct{}{}
			audience = append(audience, id)
		}
	}

	var imagePath string
	if fh := singleUploadedFile(r, "image"); fh != nil {
		var err error
		imagePath, err = utils.SaveUpload(fh)
		if err != nil {
			httpError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	if content == "" && imagePath == "" {
		httpError(w, http.StatusBadRequest, "post must have content or an image")
		return
	}
	removeUploadOnFailure := true
	defer func() {
		if removeUploadOnFailure && imagePath != "" {
			_ = os.Remove(imagePath)
		}
	}()

	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to start transaction")
		return
	}
	defer tx.Rollback() //nolint:errcheck // no-op once committed

	res, err := tx.ExecContext(r.Context(),
		`INSERT INTO posts (author_id, group_id, content, image_path, privacy) VALUES (?, NULLIF(?, ''), ?, NULLIF(?, ''), ?)`,
		authorID, groupID, content, imagePath, privacy,
	)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to create post")
		return
	}
	postID, err := res.LastInsertId()
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to create post")
		return
	}

	if privacy == models.PostPrivacyPrivate {
		stmt, err := tx.PrepareContext(r.Context(),
			`INSERT INTO post_audience (post_id, allowed_user_id) VALUES (?, ?)`)
		if err != nil {
			httpError(w, http.StatusInternalServerError, "failed to save post audience")
			return
		}
		defer stmt.Close()
		for _, userID := range audience {
			if _, err := stmt.ExecContext(r.Context(), postID, userID); err != nil {
				httpError(w, http.StatusInternalServerError, "failed to save post audience")
				return
			}
		}
	}

	if err := tx.Commit(); err != nil {
		httpError(w, http.StatusInternalServerError, "failed to save post")
		return
	}
	author, err := getUserByID(r.Context(), h.DB, authorID)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to load post author")
		return
	}

	removeUploadOnFailure = false
	writeJSON(w, http.StatusCreated, models.Post{
		ID:        postID,
		AuthorID:  authorID,
		Author:    publicProfilePointer(author),
		GroupID:   groupID,
		Content:   content,
		ImagePath: imagePath,
		Privacy:   privacy,
		Audience:  audience,
	})
}

// GetFeed handles GET /feed, returning posts visible to the caller: their
// own posts, all public posts, almost_private posts from users they have
// an accepted follow of, and private posts they're explicitly listed as
// audience for. Supports ?limit= and ?offset= for pagination.
func (h *PostHandler) GetFeed(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	limit, offset := pageParams(r, maxFeedPageSize)

	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT DISTINCT p.id, p.author_id, COALESCE(p.group_id, ''), p.content, COALESCE(p.image_path, ''), p.privacy, p.created_at,
		       u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''),
		       COALESCE(u.avatar_path, ''), u.is_public
		  FROM posts p
		  JOIN users u ON u.id = p.author_id
		  LEFT JOIN post_audience pa ON pa.post_id = p.id AND pa.allowed_user_id = ?
		  LEFT JOIN followers f ON f.follower_id = ? AND f.followee_id = p.author_id AND f.status = 'accepted'
		 WHERE p.group_id IS NULL AND (p.author_id = ?
		    OR p.privacy = 'public'
		    OR (p.privacy = 'almost_private' AND f.follower_id IS NOT NULL)
		    OR (p.privacy = 'private' AND pa.allowed_user_id IS NOT NULL))
		 ORDER BY p.created_at DESC
		 LIMIT ? OFFSET ?`,
		viewerID, viewerID, viewerID, limit, offset,
	)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to load feed")
		return
	}
	defer rows.Close()

	posts := make([]models.Post, 0)
	for rows.Next() {
		var p models.Post
		var author models.PublicProfile
		if err := rows.Scan(&p.ID, &p.AuthorID, &p.GroupID, &p.Content, &p.ImagePath, &p.Privacy, &p.CreatedAt,
			&author.ID, &author.FirstName, &author.LastName, &author.Nickname,
			&author.AvatarPath, &author.IsPublic); err != nil {
			httpError(w, http.StatusInternalServerError, "failed to read feed")
			return
		}
		author.IsPrivate = !author.IsPublic
		p.Author = &author
		posts = append(posts, p)
	}
	if err := rows.Err(); err != nil {
		httpError(w, http.StatusInternalServerError, "failed to read feed")
		return
	}

	writeJSON(w, http.StatusOK, posts)
}

// GetGroupPosts returns posts visible only to members of the requested group.
func (h *PostHandler) GetGroupPosts(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := middleware.UserIDFromContext(r.Context())
	groupID := strings.TrimSpace(r.PathValue("id"))
	if !ok || groupID == "" || !isGroupMember(r.Context(), h.DB, groupID, viewerID) {
		httpError(w, http.StatusForbidden, "group membership required")
		return
	}
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT p.id, p.author_id, p.group_id, p.content, COALESCE(p.image_path, ''), p.privacy, p.created_at,
		       u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar_path, ''), u.is_public
		FROM posts p JOIN users u ON u.id = p.author_id
		WHERE p.group_id = ? ORDER BY p.created_at DESC`, groupID)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to load group posts")
		return
	}
	defer rows.Close()
	posts := make([]models.Post, 0)
	for rows.Next() {
		var post models.Post
		var author models.PublicProfile
		if err := rows.Scan(&post.ID, &post.AuthorID, &post.GroupID, &post.Content, &post.ImagePath, &post.Privacy, &post.CreatedAt,
			&author.ID, &author.FirstName, &author.LastName, &author.Nickname, &author.AvatarPath, &author.IsPublic); err != nil {
			httpError(w, http.StatusInternalServerError, "failed to read group posts")
			return
		}
		author.IsPrivate = !author.IsPublic
		post.Author = &author
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		httpError(w, http.StatusInternalServerError, "failed to read group posts")
		return
	}
	writeJSON(w, http.StatusOK, posts)
}

func publicProfilePointer(user *models.User) *models.PublicProfile {
	profile := user.ToPublicProfile()
	return &profile
}

// GetPost handles GET /posts/{id}, applying the same privacy rules as the
// feed to a single post.
func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middleware.UserIDFromContext(r.Context())

	postID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpError(w, http.StatusBadRequest, "invalid post id")
		return
	}

	post, err := getPostByID(r.Context(), h.DB, postID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		httpError(w, http.StatusNotFound, "post not found")
		return
	case err != nil:
		httpError(w, http.StatusInternalServerError, "failed to load post")
		return
	}

	visible, err := canViewPost(r.Context(), h.DB, viewerID, post)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to resolve post visibility")
		return
	}
	if !visible {
		// 404, not 403: don't reveal that a post the viewer can't see
		// exists at all.
		httpError(w, http.StatusNotFound, "post not found")
		return
	}

	writeJSON(w, http.StatusOK, post)
}

func getPostByID(ctx context.Context, db *sql.DB, id int64) (*models.Post, error) {
	var p models.Post
	err := db.QueryRowContext(ctx, `
		SELECT id, author_id, COALESCE(group_id, ''), content, COALESCE(image_path, ''), privacy, created_at
		  FROM posts
		 WHERE id = ?`, id,
	).Scan(&p.ID, &p.AuthorID, &p.GroupID, &p.Content, &p.ImagePath, &p.Privacy, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// canViewPost applies the feed's visibility rules to a single, already
// loaded post for a possibly-anonymous viewer (viewerID == 0). Shared by
// GetPost and the comment handlers, since comment visibility follows post
// visibility.
func canViewPost(ctx context.Context, db *sql.DB, viewerID int64, post *models.Post) (bool, error) {
	if post.GroupID != "" {
		return isGroupMember(ctx, db, post.GroupID, viewerID), nil
	}
	if post.Privacy == models.PostPrivacyPublic || (viewerID != 0 && post.AuthorID == viewerID) {
		return true, nil
	}
	if viewerID == 0 {
		return false, nil
	}

	switch post.Privacy {
	case models.PostPrivacyAlmostPrivate:
		return isAcceptedFollower(ctx, db, viewerID, post.AuthorID)
	case models.PostPrivacyPrivate:
		var exists bool
		err := db.QueryRowContext(ctx,
			`SELECT EXISTS(SELECT 1 FROM post_audience WHERE post_id = ? AND allowed_user_id = ?)`,
			post.ID, viewerID,
		).Scan(&exists)
		return exists, err
	default:
		return false, nil
	}
}

func isGroupMember(ctx context.Context, db *sql.DB, groupID string, userID int64) bool {
	var exists bool
	err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ?)`, groupID, userID).Scan(&exists)
	return err == nil && exists
}

// singleUploadedFile returns the first file for the given multipart form
// field, or nil if none was provided.
func singleUploadedFile(r *http.Request, field string) *multipart.FileHeader {
	if r.MultipartForm == nil {
		return nil
	}
	files := r.MultipartForm.File[field]
	if len(files) == 0 {
		return nil
	}
	return files[0]
}

// pageParams reads "limit" and "offset" query params with sane bounds,
// falling back to max/0 for missing or invalid values.
func pageParams(r *http.Request, max int) (limit, offset int) {
	limit = max
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 && v <= max {
		limit = v
	}
	if v, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	return limit, offset
}
