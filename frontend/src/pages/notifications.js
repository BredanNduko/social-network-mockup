import { useEffect, useState } from 'react';
import { api } from '../lib/api';

export default function NotificationsPage() {
	const [notifications, setNotifications] = useState([]);
	const [error, setError] = useState(null);

	useEffect(() => {
		api.get('/api/notifications')
			.then((data) => setNotifications(data.notifications || []))
			.catch((err) => setError(err.message || 'Could not load notifications.'));
	}, []);

	async function markRead(id) {
		await api.patch(`/api/notifications/${id}/read`);
		setNotifications((previous) => previous.map((notification) => (
			notification.id === id ? { ...notification, is_read: true } : notification
		)));
	}

	return (
		<main>
			<h1>Notifications</h1>
			{error && <p>{error}</p>}
			{notifications.length === 0 ? <p>No notifications.</p> : (
				<ul>
					{notifications.map((notification) => (
						<li key={notification.id}>
							<span>{notification.type}</span>
							{!notification.is_read && <button onClick={() => markRead(notification.id)}>Mark read</button>}
						</li>
					))}
				</ul>
			)}
		</main>
	);
}
