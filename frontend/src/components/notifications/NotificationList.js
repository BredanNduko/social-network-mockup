import { useNotifications } from '../../context/NotificationContext';

export default function NotificationList() {
  const {
    notifications,
    loading,
    markAsRead,
    markAllAsRead,
  } = useNotifications();

  if (loading) {
    return <p>Loading notifications...</p>;
  }

  return (
    <section>
      <div>
        <h2>Notifications</h2>

        {notifications.some((notification) => !notification.is_read) && (
          <button type="button" onClick={markAllAsRead}>
            Mark all as read
          </button>
        )}
      </div>

      {notifications.length === 0 ? (
        <p>No notifications.</p>
      ) : (
        <ul>
          {notifications.map((notification) => (
            <li
              key={notification.id}
              style={{
                fontWeight: notification.is_read ? 'normal' : 'bold',
              }}
            >
              <button
                type="button"
                onClick={() => {
                  if (!notification.is_read) {
                    markAsRead(notification.id);
                  }
                }}
              >
                {notification.message ||
                  notification.content ||
                  'New notification'}
              </button>

              {notification.created_at && (
                <small>{notification.created_at}</small>
              )}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}