import Link from 'next/link';
import { useNotifications } from '../../context/NotificationContext';

export default function NotificationBell() {
  const { unreadCount } = useNotifications();

  return (
    <Link href="/notifications">
      <span aria-label="Notifications">
        🔔
        {unreadCount > 0 && (
          <span>
            {unreadCount > 99 ? '99+' : unreadCount}
          </span>
        )}
      </span>
    </Link>
  );
}