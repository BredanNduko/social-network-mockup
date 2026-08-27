import { useState } from 'react';
import { api } from '../../lib/api';

export default function ChatList({ onSelect }) {
  const [query, setQuery] = useState('');
  const [users, setUsers] = useState([]);
  const [error, setError] = useState(null);

  async function search(event) {
    event.preventDefault();
    if (!query.trim()) return;
    try {
      const data = await api.get(`/api/profile/search?q=${encodeURIComponent(query.trim())}`);
      setUsers(data.users || []);
      setError(null);
    } catch (err) {
      setError(err.message || 'Search failed.');
    }
  }

  return (
    <aside className="chat-panel">
      <h2>People</h2>
      <form onSubmit={search}>
        <input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Search people" aria-label="Search people" />
        <button className="button-secondary" type="submit">Search</button>
      </form>
      {error && <p className="error-message">{error}</p>}
      <ul className="clean-list">
        {users.map((user) => (
          <li key={user.id}>
            <button className="button-secondary" onClick={() => onSelect(user)}>{user.first_name} {user.last_name}</button>
          </li>
        ))}
      </ul>
    </aside>
  );
}
