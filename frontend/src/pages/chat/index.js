import { useState } from 'react';
import ChatList from '../../components/chat/ChatList';
import ChatWindow from '../../components/chat/ChatWindow';

export default function ChatPage() {
	const [recipient, setRecipient] = useState(null);

	return (
		<main>
			<h1>Chat</h1>
			<div style={{ display: 'flex', gap: '2rem' }}><ChatList onSelect={setRecipient} /><ChatWindow recipient={recipient} /></div>
		</main>
	);
}
