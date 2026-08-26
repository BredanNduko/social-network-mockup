import { useEffect, useState } from 'react';
import { api } from '../lib/api';
import NotificationList from '../components/notifications/NotificationList';

export default function NotificationsPage() {
	return (
		<main>
			<h1>Notifications</h1>
			<NotificationList />
		</main>
	);
}
