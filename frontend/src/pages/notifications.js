import NotificationList from '../components/notifications/NotificationList';

export default function NotificationsPage() {
  return (
    <main className="content-column">
      <div className="page-heading">
        <p className="eyebrow">Activity</p>
        <h1>Notifications</h1>
      </div>
      <NotificationList />
    </main>
  );
}
