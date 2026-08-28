import { useCallback, useEffect, useState } from "react";
import { api, mediaUrl } from "../../lib/api";
import { useAuth } from "../../context/AuthContext";

export default function CommentSection({ postId, onCountChange }) {
  const { user } = useAuth();
  const [comments, setComments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [content, setContent] = useState("");
  const [image, setImage] = useState(null);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState(null);
  const [editingId, setEditingId] = useState(null);
  const [editContent, setEditContent] = useState("");

  const fetchComments = useCallback(async () => {
    setLoading(true);
    try {
      const response = await api.get(`/api/posts/${postId}/comments`);
      const nextComments = response.comments || response.data || response || [];
      setComments(nextComments);
      onCountChange?.(response.comment_count ?? nextComments.length);
    } catch (err) {
      setError(err.message || "Could not load comments.");
    } finally {
      setLoading(false);
    }
  }, [postId]);

  useEffect(() => {
    fetchComments();
  }, [fetchComments]);

  async function handleSubmit(event) {
    event.preventDefault();
    if (!content.trim() && !image) return;
    setSubmitting(true);
    setError(null);
    const formData = new FormData();
    formData.append("content", content.trim());
    if (image) formData.append("image", image);
    try {
      const created = await api.post(`/api/posts/${postId}/comments`, formData);
      setComments((current) => {
        onCountChange?.(current.length + 1);
        return [...current, created];
      });
      setContent("");
      setImage(null);
    } catch (err) {
      setError(err.message || "Could not create comment.");
    } finally {
      setSubmitting(false);
    }
  }

  async function saveEdit(commentId) {
    const value = editContent.trim();
    if (!value || submitting) return;
    setSubmitting(true);
    setError(null);
    try {
      const updated = await api.patch(`/api/comments/${commentId}`, {
        content: value,
      });
      setComments((current) =>
        current.map((comment) =>
          comment.id === commentId ? updated : comment,
        ),
      );
      setEditingId(null);
      setEditContent("");
    } catch (err) {
      setError(err.message || "Could not update comment.");
    } finally {
      setSubmitting(false);
    }
  }

  async function deleteComment(commentId) {
    setSubmitting(true);
    setError(null);
    try {
      await api.delete(`/api/comments/${commentId}`);
      setComments((current) => {
        onCountChange?.(Math.max(0, current.length - 1));
        return current.filter((comment) => comment.id !== commentId);
      });
    } catch (err) {
      setError(err.message || "Could not delete comment.");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="comment-section">
      {error && (
        <div>
          <p className="error-message" role="alert">
            {error}
          </p>
          <button className="button-secondary" onClick={fetchComments}>
            Retry
          </button>
        </div>
      )}
      {loading ? (
        <p className="muted">Loading comments...</p>
      ) : comments.length === 0 ? (
        <p className="muted">No comments yet. Be the first to comment.</p>
      ) : (
        <ul className="clean-list">
          {comments.map((comment) => (
            <li key={comment.id} className="list-row">
              <div>
                <strong>
                  {comment.author
                    ? `${comment.author.first_name} ${comment.author.last_name}`
                    : `User ${comment.author_id}`}
                </strong>
                {editingId === comment.id ? (
                  <>
                    <textarea
                      value={editContent}
                      onChange={(event) => setEditContent(event.target.value)}
                    />
                    <div className="button-row">
                      <button
                        className="button-primary"
                        onClick={() => saveEdit(comment.id)}
                        disabled={submitting}
                      >
                        Save
                      </button>
                      <button
                        className="button-secondary"
                        onClick={() => setEditingId(null)}
                        disabled={submitting}
                      >
                        Cancel
                      </button>
                    </div>
                  </>
                ) : (
                  <p className="post-content">{comment.content}</p>
                )}
                {comment.image_path && (
                  <img
                    className="post-image"
                    src={mediaUrl(comment.image_path)}
                    alt="Comment attachment"
                  />
                )}
                {String(comment.author_id) === String(user?.id) &&
                  editingId !== comment.id && (
                    <div className="button-row">
                      <button
                        className="button-secondary"
                        onClick={() => {
                          setEditingId(comment.id);
                          setEditContent(comment.content);
                        }}
                      >
                        Edit
                      </button>
                      <button
                        className="button-secondary"
                        onClick={() => deleteComment(comment.id)}
                        disabled={submitting}
                      >
                        Delete
                      </button>
                    </div>
                  )}
              </div>
            </li>
          ))}
        </ul>
      )}
      <form onSubmit={handleSubmit}>
        <label>
          Comment
          <textarea
            value={content}
            onChange={(event) => setContent(event.target.value)}
            placeholder="Write a comment..."
          />
        </label>
        <input
          type="file"
          accept="image/jpeg,image/png,image/gif"
          onChange={(event) => setImage(event.target.files[0] || null)}
        />
        {error && <p className="error-message">{error}</p>}
        <button className="button-primary" type="submit" disabled={submitting}>
          {submitting ? "Posting..." : "Comment"}
        </button>
      </form>
    </div>
  );
}
