import { useState } from 'react';
import ChatList from '../../components/chat/ChatList';
import ChatWindow from '../../components/chat/ChatWindow';
import GroupChatWindow from '../../components/chat/GroupChatWindow';
import { api } from '../../lib/api';

export default function ChatPage() {
	const [mode, setMode] = useState('private');
	const [recipient, setRecipient] = useState(null);
	const [group, setGroup] = useState(null);
	const [groups, setGroups] = useState([]);
	const [groupError, setGroupError] = useState(null);

	async function showGroups() {
		setMode('group');
		if (groups.length > 0) return;
		try {
			const data = await api.get('/api/groups');
			setGroups((data.groups || []).filter((item) => item.is_member));
			setGroupError(null);
		} catch (err) {
			setGroupError(err.message || 'Could not load your groups.');
		}
	}

	return (
		<main>
			<h1>Chat</h1>
			<div role="tablist" aria-label="Chat type">
				<button onClick={() => setMode('private')} aria-selected={mode === 'private'}>People</button>
				<button onClick={showGroups} aria-selected={mode === 'group'}>Group rooms</button>
			</div>
			{mode === 'private' ? (
				<div style={{ display: 'flex', gap: '2rem' }}><ChatList onSelect={setRecipient} /><ChatWindow recipient={recipient} /></div>
			) : (
				<div style={{ display: 'flex', gap: '2rem' }}>
					<aside><h2>My groups</h2>{groupError && <p>{groupError}</p>}<ul>{groups.map((item) => <li key={item.id}><button onClick={() => setGroup(item)}>{item.title}</button></li>)}</ul>{groups.length === 0 && !groupError && <p>You are not a member of any groups.</p>}</aside>
					<GroupChatWindow group={group} />
				</div>
			)}
		</main>
	);
}
