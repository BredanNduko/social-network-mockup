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

  function toggleAllowedUser(userId) {
    setAllowedUsers((current) => current.includes(userId)
      ? current.filter((id) => id !== userId)
      : [...current, userId]);
  }

  async function handleSubmit(event) {
    event.preventDefault();
    if (!content.trim() && !image) {
      setError('Add some text or an image before posting.');
      return;
    }
    if (!groupId && privacy === 'private' && allowedUsers.length === 0) {
      setError('Choose at least one follower for a private post.');
      return;
    }

    setSubmitting(true);
    setError(null);
    const formData = new FormData();
    formData.append('content', content.trim());
    if (image) formData.append('image', image);

    if (groupId) {
      formData.append('group_id', groupId);
    } else {
      formData.append('privacy', privacy);
      if (privacy === 'private') allowedUsers.forEach((id) => formData.append('audience', id));
    }

    try {
      const response = await api.post('/api/posts', formData);
      onPostCreated(response.data || response);
      setContent('');
      setImage(null);
      setPrivacy('public');
      setAllowedUsers([]);
    } catch (err) {
      setError(err.message || 'Could not create the post.');
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form onSubmit={handleSubmit}>
      <label>
        {groupId ? 'Write a group post' : 'Create a post'}
        <textarea value={content} onChange={(event) => setContent(event.target.value)} placeholder="What's on your mind?" />
      </label>
      <label>
        Image or GIF (optional)
        <input type="file" accept="image/jpeg,image/png,image/gif" onChange={(event) => setImage(event.target.files[0] || null)} />
      </label>

      {!groupId && (
        <label>
          Privacy
          <select value={privacy} onChange={(event) => setPrivacy(event.target.value)}>
            {PRIVACY_OPTIONS.map((option) => <option key={option.value} value={option.value}>{option.label}</option>)}
          </select>
        </label>
      )}

      {!groupId && privacy === 'private' && (
        <fieldset>
          <legend>Choose followers who can see this post</legend>
          {followers.length === 0 ? <p className="muted">You do not have any accepted followers yet.</p> : followers.map((follower) => (
            <label key={follower.id}>
              <input type="checkbox" checked={allowedUsers.includes(follower.id)} onChange={() => toggleAllowedUser(follower.id)} />
              {follower.first_name} {follower.last_name}
            </label>
          ))}
        </fieldset>
      )}

      {error && <p className="error-message" role="alert">{error}</p>}
      <button className="button-primary" type="submit" disabled={submitting}>
        {submitting ? 'Posting...' : 'Post'}
      </button>
    </form>
  );
}
