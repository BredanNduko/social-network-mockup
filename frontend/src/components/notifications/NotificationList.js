import { useState } from 'react';
import { api } from '../../lib/api';
import { useNotifications } from '../../context/NotificationContext';

export default function NotificationList() {
	const { notifications, markRead } = useNotifications();
	const [busy, setBusy] = useState(null);

	async function decideJoinRequest(item, action) {
		let payload;
		try {
			payload = JSON.parse(item.payload || '{}');
		} catch (_) {
			return;
		}
		if (!payload.request_id) return;
		setBusy(item.id);
		try {
			await api.patch(`/api/groups/invitations/${payload.request_id}`, { action });
			await markRead(item.id);
		} finally {
			setBusy(null);
		}
	}

	return (
		<ul>
			{notifications.map((item) => {
				let payload = {};
				try { payload = JSON.parse(item.payload || '{}'); } catch (_) {}
				const isJoinRequest = item.type === 'group_join_request' && payload.request_id;
				return (
					<li key={item.id}>
						<span>{item.type}</span>
						{isJoinRequest && (
							<>
								<button onClick={() => decideJoinRequest(item, 'accept')} disabled={busy === item.id}>Accept</button>
								<button onClick={() => decideJoinRequest(item, 'decline')} disabled={busy === item.id}>Decline</button>
							</>
						)}
						{!item.is_read && <button onClick={() => markRead(item.id)}>Mark read</button>}
					</li>
				);
			})}
		</ul>
	);
}
