import Link from 'next/link';
import { useNotifications } from '../../context/NotificationContext';

export default function NotificationBell() {
	const { unreadCount } = useNotifications();
	return <Link href="/notifications" aria-label="Notifications">Notifications ({unreadCount})</Link>;
}
