import { useCallback, useEffect, useState } from 'react';
import { api, mediaUrl } from '../../lib/api';

export default function CommentSection({ postId }) {
  const [comments, setComments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [content, setContent] = useState('');
  const [image, setImage] = useState(null);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState(null);

  const fetchComments = useCallback(async () => {
    setLoading(true);
    try {
      const response = await api.get(`/api/posts/${postId}/comments`);
      setComments(response.comments || response.data || response || []);
    } catch (err) {
      setError(err.message || 'Could not load comments.');
    } finally {
      setLoading(false);
    }
  }, [postId]);

  useEffect(() => { fetchComments(); }, [fetchComments]);

  async function handleSubmit(event) {
    event.preventDefault();
    if (!content.trim() && !image) return;
    setSubmitting(true);
    setError(null);
    const formData = new FormData();
    formData.append('content', content.trim());
    if (image) formData.append('image', image);
    try {
      await api.post(`/api/posts/${postId}/comments`, formData);
      setContent('');
      setImage(null);
      await fetchComments();
    } catch (err) {
      setError(err.message || 'Could not create comment.');
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="comment-section">
      {loading ? <p className="muted">Loading comments...</p> : (
        <ul className="clean-list">
          {comments.map((comment) => (
            <li key={comment.id} className="list-row">
              <div>
                <strong>{comment.author ? `${comment.author.first_name} ${comment.author.last_name}` : `User ${comment.author_id}`}</strong>
                <p className="post-content">{comment.content}</p>
                {comment.image_path && <img className="post-image" src={mediaUrl(comment.image_path)} alt="Comment attachment" />}
              </div>
            </li>
          ))}
        </ul>
      )}
      <form onSubmit={handleSubmit}>
        <label>
          Comment
          <textarea value={content} onChange={(event) => setContent(event.target.value)} placeholder="Write a comment..." />
        </label>
        <input type="file" accept="image/jpeg,image/png,image/gif" onChange={(event) => setImage(event.target.files[0] || null)} />
        {error && <p className="error-message">{error}</p>}
        <button className="button-primary" type="submit" disabled={submitting}>{submitting ? 'Posting...' : 'Comment'}</button>
      </form>
    </div>
  );
}
