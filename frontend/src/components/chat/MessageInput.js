import { useState } from 'react';

export default function MessageInput({ onSend, disabled = false }) {
	const [content, setContent] = useState('');

	function submit(event) {
		event.preventDefault();
		if (!content.trim()) return;
		onSend(content.trim());
		setContent('');
	}

	return <form onSubmit={submit}><input value={content} onChange={(event) => setContent(event.target.value)} placeholder="Write a message" disabled={disabled} /><button type="submit" disabled={disabled}>Send</button></form>;
}
