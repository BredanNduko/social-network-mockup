import { useEffect, useState } from 'react';
import { api } from '../../lib/api';

export default function ChatPage() {
	const [message, setMessage] = useState('');
	const [messages, setMessages] = useState([]);
	const [error, setError] = useState(null);

	useEffect(() => {
		api.get('/api/chat/private')
			.then((data) => setMessages(data.messages || data || []))
			.catch((err) => setError(err.message || 'Select a conversation to start chatting.'));
	}, []);

	function handleSubmit(event) {
		event.preventDefault();
		if (!message.trim()) return;
		setError('Choose a conversation before sending a message.');
	}

	return (
		<main>
			<h1>Chat</h1>
			{error && <p>{error}</p>}
			<ul>{messages.map((item) => <li key={item.id}>{item.content || item.message}</li>)}</ul>
			<form onSubmit={handleSubmit}>
				<input value={message} onChange={(event) => setMessage(event.target.value)} placeholder="Write a message" />
				<button type="submit">Send</button>
			</form>
		</main>
	);
}
