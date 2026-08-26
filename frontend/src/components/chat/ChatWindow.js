import { useEffect, useState } from 'react';
import { api } from '../../lib/api';
import { useSocket } from '../../context/SocketContext';
import MessageInput from './MessageInput';

export default function ChatWindow({ recipient }) {
	const { connected, sendMessage, subscribe } = useSocket();
	const [messages, setMessages] = useState([]);
	const [error, setError] = useState(null);

	useEffect(() => {
		if (!recipient) return undefined;
		api.get(`/api/chat/private/${recipient.id}`).then((data) => setMessages(data.messages || [])).catch((err) => setError(err.message));
		return subscribe((message) => {
			if (message.type !== 'private_message') return;
			const item = message.data;
			if (item.sender_id === String(recipient.id) || item.recipient_id === String(recipient.id)) setMessages((previous) => [...previous, item]);
		});
	}, [recipient, subscribe]);

	function send(content) {
		try {
			if (connected) sendMessage({ type: 'private_message', recipient_id: String(recipient.id), content });
			else api.post('/api/chat/private', { recipient_id: String(recipient.id), content }).then((message) => setMessages((previous) => [...previous, message]));
		} catch (err) { setError(err.message); }
	}

	if (!recipient) return <p>Select a person to start chatting.</p>;
	return <section><h2>Chat with {recipient.first_name} {recipient.last_name}</h2>{error && <p>{error}</p>}<ul>{messages.map((message) => <li key={message.id}>{message.content}</li>)}</ul><MessageInput onSend={send} disabled={!connected} /><small>{connected ? 'Connected' : 'Connecting...'}</small></section>;
}
