import { useNotifications } from '../../context/NotificationContext';

export default function NotificationList() {
	const { notifications, markRead } = useNotifications();
	return <ul>{notifications.map((item) => <li key={item.id}><span>{item.type}</span>{!item.is_read && <button onClick={() => markRead(item.id)}>Mark read</button>}</li>)}</ul>;
}
