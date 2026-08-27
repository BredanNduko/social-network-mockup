import Link from 'next/link';
import { useNotifications } from '../../context/NotificationContext';

export default function NotificationBell() {
  const { unreadCount } = useNotifications();
  return (
    <Link
      href="/notifications"
      className="notification-bell"
      aria-label={`Notifications${unreadCount ? `, ${unreadCount} unread` : ''}`}
      title="Notifications"
    >
      <span aria-hidden="true">🔔</span>
      {unreadCount > 0 && <span className="notification-badge">{unreadCount > 99 ? '99+' : unreadCount}</span>}
    </Link>
  );
}
