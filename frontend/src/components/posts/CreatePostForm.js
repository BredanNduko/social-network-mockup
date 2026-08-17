import { useState } from 'react';
import { api } from '../../lib/api';

const PRIVACY_OPTIONS = [
  { value: 'public', label: 'Public' },
  { value: 'almost_private', label: 'Followers only' },
  { value: 'private', label: 'Specific followers' },
];

export default function CreatePostForm({ followers = [], onPostCreated, groupId = null }) {
  const [content, setContent] = useState('');
  const [image, setImage] = useState(null);
  const [privacy, setPrivacy] = useState('public');
  const [allowedUsers, setAllowedUsers] = useState([]);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState(null);

  const toggleAllowedUser = (userId) => {
    setAllowedUsers((prev) =>
      prev.includes(userId) ? prev.filter((id) => id !== userId) : [...prev, userId]
    );
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!content.trim() && !image) return;

    setSubmitting(true);
    setError(null);

    const formData = new FormData();
    formData.append('content', content);
    if (image) formData.append('image', image);
    if (groupId) {
      formData.append('group_id', groupId);
    } else {
      formData.append('privacy', privacy);
      if (privacy === 'private') {
        allowedUsers.forEach((id) => formData.append('allowed_user_ids', id));
      }
    }

    try {
      const res = await api.post('/api/posts', formData);
      onPostCreated(res.data);
      setContent('');
      setImage(null);
      setPrivacy('public');
      setAllowedUsers([]);
    } catch (err) {
      setError('Could not create post. Please try again.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <form onSubmit={handleSubmit}>
      <textarea
        value={content}
        onChange={(e) => setContent(e.target.value)}
        placeholder="What's on your mind?"
      />
      <input
        type="file"
        accept="image/jpeg,image/png,image/gif"
        onChange={(e) => setImage(e.target.files[0] || null)}
      />

      {!groupId && (
        <div>
          <select value={privacy} onChange={(e) => setPrivacy(e.target.value)}>
            {PRIVACY_OPTIONS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </select>

          {privacy === 'private' && (
            <fieldset>
              <legend>Choose who can see this post</legend>
              {followers.map((f) => (
                <label key={f.id}>
                  <input
                    type="checkbox"
                    checked={allowedUsers.includes(f.id)}
                    onChange={() => toggleAllowedUser(f.id)}
                  />
                  {f.first_name} {f.last_name}
                </label>
              ))}
            </fieldset>
          )}
        </div>
      )}

      {error && <p role="alert">{error}</p>}
      <button type="submit" disabled={submitting}>
        {submitting ? 'Posting...' : 'Post'}
      </button>
    </form>
  );
}