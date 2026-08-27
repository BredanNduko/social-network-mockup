import { useState, useEffect, useCallback } from 'react';
import { api } from '../../lib/api';
import { mediaUrl } from '../../lib/api';

export default function CommentSection({ postId }) {
  const [comments, setComments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [content, setContent] = useState('');
  const [image, setImage] = useState(null);
  const [submitting, setSubmitting] = useState(false);

  const fetchComments = useCallback(async () => {
    setLoading(true);
    try {
      const res = await api.get(`/api/posts/${postId}/comments`);
      setComments(res.comments || res.data || res || []);
    } finally {
      setLoading(false);
    }
  }, [postId]);

  useEffect(() => {
    fetchComments();
  }, [fetchComments]);

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!content.trim() && !image) return;

    setSubmitting(true);
    const formData = new FormData();
    formData.append('content', content);
    if (image) formData.append('image', image);

    try {
      await api.post(`/api/posts/${postId}/comments`, formData);
      setContent('');
      setImage(null);
      fetchComments();
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div>
      {loading ? (
        <p>Loading comments...</p>
      ) : (
        <ul>
          {comments.map((c) => (
            <li key={c.id}>
              <strong>
                {c.author?.first_name || `User ${c.author_id}`}
                {c.author?.last_name ? ` ${c.author.last_name}` : ''}
              </strong>
              <p>{c.content}</p>
              {c.image_path && <img src={mediaUrl(c.image_path)} alt="Comment attachment" width={200} />}
            </li>
          ))}
        </ul>
      )}

      <form onSubmit={handleSubmit}>
        <textarea
          value={content}
          onChange={(e) => setContent(e.target.value)}
          placeholder="Write a comment..."
        />
        <input
          type="file"
          accept="image/jpeg,image/png,image/gif"
          onChange={(e) => setImage(e.target.files[0] || null)}
        />
        <button type="submit" disabled={submitting}>
          {submitting ? 'Posting...' : 'Comment'}
        </button>
      </form>
    </div>
  );
}