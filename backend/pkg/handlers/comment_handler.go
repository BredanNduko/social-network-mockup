package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/middleware"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/models"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/utils"
)

const maxCommentsPageSize = 100

// CommentHandler exposes comment creation and listing endpoints.
type CommentHandler struct {
	DB *sql.DB
}

func NewCommentHandler(db *sql.DB) *CommentHandler {
	return &CommentHandler{DB: db}
}

// CreateComment handles POST /posts/{id}/comments. Expects a multipart
// form with an optional "content" field and an optional "image" file; at
// least one of the two is required. A caller must be able to view the post
// itself (same privacy rules as GetPost) to comment on it.
func (h *CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.UserIDFromContext(r.Context())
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
	switch {
	case errors.Is(err, sql.ErrNoRows):
		httpError(w, http.StatusNotFound, "post not found")
		return
	case err != nil:
		httpError(w, http.StatusInternalServerError, "failed to load post")
		return
	}

	visible, err := canViewPost(r.Context(), h.DB, authorID, post)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to resolve post visibility")
		return
	}
	if !visible {
		httpError(w, http.StatusNotFound, "post not found")
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		httpError(w, http.StatusBadRequest, "invalid form data")
		return
	}
	content := strings.TrimSpace(r.FormValue("content"))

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
		httpError(w, http.StatusBadRequest, "comment must have content or an image")
		return
	}
	if len([]rune(content)) > 5000 {
		if imagePath != "" {
			_ = os.Remove(imagePath)
		}
		httpError(w, http.StatusBadRequest, "comment content is too long")
		return
	}

	res, err := h.DB.ExecContext(r.Context(),
		`INSERT INTO comments (post_id, author_id, content, image_path) VALUES (?, ?, ?, NULLIF(?, ''))`,
		postID, authorID, content, imagePath,
	)
	if err != nil {
		if imagePath != "" {
			_ = os.Remove(imagePath)
		}
		httpError(w, http.StatusInternalServerError, "failed to create comment")
		return
	}
	commentID, err := res.LastInsertId()
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to create comment")
		return
	}

	comment, err := h.commentByID(r, commentID)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to load created comment")
		return
	}
	writeJSON(w, http.StatusCreated, comment)
}

func (h *CommentHandler) CommentCount(w http.ResponseWriter, r *http.Request) {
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
	if err := h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM comments WHERE post_id = ?`, postID).Scan(&count); err != nil {
		httpError(w, http.StatusInternalServerError, "failed to count comments")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"comment_count": count})
}

func (h *CommentHandler) UpdateComment(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	commentID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpError(w, http.StatusBadRequest, "invalid comment id")
		return
	}
	var request struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	content := strings.TrimSpace(request.Content)
	if content == "" || len([]rune(content)) > 5000 {
		httpError(w, http.StatusBadRequest, "comment must contain 1 to 5000 characters")
		return
	}
	result, err := h.DB.ExecContext(r.Context(), `UPDATE comments SET content = ? WHERE id = ? AND author_id = ?`, content, commentID, authorID)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to update comment")
		return
	}
	count, _ := result.RowsAffected()
	if count == 0 {
		httpError(w, http.StatusNotFound, "comment not found or not owned by you")
		return
	}
	comment, err := h.commentByID(r, commentID)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to load updated comment")
		return
	}
	writeJSON(w, http.StatusOK, comment)
}

func (h *CommentHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	commentID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpError(w, http.StatusBadRequest, "invalid comment id")
		return
	}
	result, err := h.DB.ExecContext(r.Context(), `DELETE FROM comments WHERE id = ? AND author_id = ?`, commentID, authorID)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to delete comment")
		return
	}
	count, _ := result.RowsAffected()
	if count == 0 {
		httpError(w, http.StatusNotFound, "comment not found or not owned by you")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *CommentHandler) commentByID(r *http.Request, commentID int64) (models.Comment, error) {
	var comment models.Comment
	var author models.PublicProfile
	err := h.DB.QueryRowContext(r.Context(), `
		SELECT c.id, c.post_id, c.author_id, c.content, COALESCE(c.image_path, ''), c.created_at,
		       u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''), COALESCE(u.avatar_path, ''), u.is_public
		FROM comments c JOIN users u ON u.id = c.author_id WHERE c.id = ?`, commentID).Scan(
		&comment.ID, &comment.PostID, &comment.AuthorID, &comment.Content, &comment.ImagePath, &comment.CreatedAt,
		&author.ID, &author.FirstName, &author.LastName, &author.Nickname, &author.AvatarPath, &author.IsPublic)
	author.IsPrivate = !author.IsPublic
	comment.Author = &author
	return comment, err
}

// GetComments handles GET /posts/{id}/comments, oldest first. The same
// visibility gate as CreateComment applies: you must be able to see the
// post to see its comments. Supports ?limit= and ?offset= for pagination.
func (h *CommentHandler) GetComments(w http.ResponseWriter, r *http.Request) {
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
		httpError(w, http.StatusNotFound, "post not found")
		return
	}

	limit, offset := pageParams(r, maxCommentsPageSize)

	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT c.id, c.post_id, c.author_id, c.content, COALESCE(c.image_path, ''), c.created_at,
		       u.id, u.first_name, u.last_name, COALESCE(u.nickname, ''),
		       COALESCE(u.avatar_path, ''), u.is_public
		  FROM comments c
		  JOIN users u ON u.id = c.author_id
		 WHERE c.post_id = ?
		 ORDER BY c.created_at ASC
		 LIMIT ? OFFSET ?`,
		postID, limit, offset,
	)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to load comments")
		return
	}
	defer rows.Close()

	comments := make([]models.Comment, 0)
	for rows.Next() {
		var c models.Comment
		var author models.PublicProfile
		if err := rows.Scan(&c.ID, &c.PostID, &c.AuthorID, &c.Content, &c.ImagePath, &c.CreatedAt,
			&author.ID, &author.FirstName, &author.LastName, &author.Nickname, &author.AvatarPath, &author.IsPublic); err != nil {
			httpError(w, http.StatusInternalServerError, "failed to read comments")
			return
		}
		author.IsPrivate = !author.IsPublic
		c.Author = &author
		comments = append(comments, c)
	}
	if err := rows.Err(); err != nil {
		httpError(w, http.StatusInternalServerError, "failed to read comments")
		return
	}

	var commentCount int
	if err := h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM comments WHERE post_id = ?`, postID).Scan(&commentCount); err != nil {
		httpError(w, http.StatusInternalServerError, "failed to count comments")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"comments": comments, "comment_count": commentCount})
}
