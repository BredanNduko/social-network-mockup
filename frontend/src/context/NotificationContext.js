import { createContext, useContext, useEffect, useState } from 'react';
import { api } from '../lib/api';
import { useAuth } from './AuthContext';
import { useSocket } from './SocketContext';

const NotificationContext = createContext(null);

export function NotificationProvider({ children }) {
	const { isAuthenticated } = useAuth();
	const { subscribe } = useSocket();
	const [notifications, setNotifications] = useState([]);

	useEffect(() => {
		if (!isAuthenticated) {
			setNotifications([]);
			return undefined;
		}
		api.get('/api/notifications').then((data) => setNotifications(data.notifications || [])).catch(() => {});
		return subscribe((message) => {
			if (message.type === 'notification') setNotifications((previous) => [message.data, ...previous]);
		});
	}, [isAuthenticated, subscribe]);

	async function markRead(id) {
		await api.patch(`/api/notifications/${id}/read`);
		setNotifications((previous) => previous.map((item) => item.id === id ? { ...item, is_read: true } : item));
	}

	return <NotificationContext.Provider value={{ notifications, unreadCount: notifications.filter((item) => !item.is_read).length, markRead }}>{children}</NotificationContext.Provider>;
}

export function useNotifications() {
	const context = useContext(NotificationContext);
	if (!context) throw new Error('useNotifications must be used within NotificationProvider');
	return context;
}
