import { useState } from 'react';
import { api } from '../../lib/api';

export default function ChatList({ onSelect }) {
	const [query, setQuery] = useState('');
	const [users, setUsers] = useState([]);
	const [error, setError] = useState(null);

	async function search(event) {
		event.preventDefault();
		try {
			const data = await api.get(`/api/profile/search?q=${encodeURIComponent(query)}`);
			setUsers(data.users || []);
			setError(null);
		} catch (err) { setError(err.message); }
	}

	return <aside><h2>People</h2><form onSubmit={search}><input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Search people" /><button type="submit">Search</button></form>{error && <p>{error}</p>}<ul>{users.map((user) => <li key={user.id}><button onClick={() => onSelect(user)}>{user.first_name} {user.last_name}</button></li>)}</ul></aside>;
}
