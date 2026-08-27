package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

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
	content := r.FormValue("content")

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

	res, err := h.DB.ExecContext(r.Context(),
		`INSERT INTO comments (post_id, author_id, content, image_path) VALUES (?, ?, ?, NULLIF(?, ''))`,
		postID, authorID, content, imagePath,
	)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to create comment")
		return
	}
	commentID, err := res.LastInsertId()
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to create comment")
		return
	}

	writeJSON(w, http.StatusCreated, models.Comment{
		ID:        commentID,
		PostID:    postID,
		AuthorID:  authorID,
		Content:   content,
		ImagePath: imagePath,
	})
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
		 WHERE post_id = ?
		 ORDER BY created_at ASC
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

	writeJSON(w, http.StatusOK, comments)
}
