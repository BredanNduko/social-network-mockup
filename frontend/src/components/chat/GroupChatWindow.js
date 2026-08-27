import { useEffect, useState } from 'react';
import { api } from '../../lib/api';
import { useSocket } from '../../context/SocketContext';
import MessageInput from './MessageInput';

export default function GroupChatWindow({ group }) {
	const { connected, sendMessage, subscribe } = useSocket();
	const [messages, setMessages] = useState([]);
	const [error, setError] = useState(null);

	useEffect(() => {
		if (!group) return undefined;
		setMessages([]);
		setError(null);
		api.get(`/api/chat/groups/${group.id}`)
			.then((data) => setMessages(data.messages || []))
			.catch((err) => setError(err.message));
		return subscribe((message) => {
			if (message.type === 'group_message' && String(message.data.group_id) === String(group.id)) {
				setMessages((previous) => [...previous, message.data]);
			}
		});
	}, [group, subscribe]);

	function send(content) {
		try {
			if (connected) {
				sendMessage({ type: 'group_message', group_id: String(group.id), content });
			} else {
				api.post(`/api/chat/groups/${group.id}`, { content }).then((message) => setMessages((previous) => [...previous, message]));
			}
		} catch (err) {
			setError(err.message);
		}
	}

	if (!group) return <p>Select a group room to start chatting.</p>;
	return (
		<section>
			<h2>{group.title}</h2>
			{error && <p role="alert">{error}</p>}
			<ul>{messages.map((message) => <li key={message.id}>{message.content}</li>)}</ul>
			<MessageInput onSend={send} />
			<small>{connected ? 'Connected' : 'Using standard delivery'}</small>
		</section>
	);
}