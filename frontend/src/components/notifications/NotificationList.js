import { useState } from 'react';
import Link from 'next/link';
import { api } from '../../lib/api';
import { useNotifications } from '../../context/NotificationContext';

const labels = {
  follow_request: 'Follow request',
  follow_accepted: 'Your follow request was accepted',
  group_invitation: 'Group invitation',
  group_join_request: 'Group join request',
  group_join_request_accepted: 'Your group request was accepted',
  group_join_request_declined: 'Your group request was declined',
  group_event: 'A new group event was created',
};

function parsePayload(payload) {
  try { return JSON.parse(payload || '{}'); } catch { return {}; }
}

export default function NotificationList() {
  const { notifications, markRead, markAllRead } = useNotifications();
  const [busy, setBusy] = useState(null);

  async function decide(item, action) {
    const payload = parsePayload(item.payload);
    if (!payload.request_id && !payload.invitation_id && !payload.from_user_id) return;

    setBusy(item.id);
    try {
      if (item.type === 'follow_request') {
        await api.post(`/api/follow/${payload.from_user_id}/${action}`);
      } else {
        const invitationId = payload.request_id || payload.invitation_id;
        await api.patch(`/api/groups/invitations/${invitationId}`, { action });
      }
      await markRead(item.id);
    } finally {
      setBusy(null);
    }
  }

  if (notifications.length === 0) {
    return <div className="list-card"><p className="muted">You have no notifications.</p></div>;
  }

  return (
    <div className="notification-list">
      <div className="notification-toolbar">
        <strong>{notifications.length} notification{notifications.length === 1 ? '' : 's'}</strong>
        <button className="button-secondary" onClick={markAllRead}>Mark all as read</button>
      </div>
      <ul className="clean-list">
        {notifications.map((item) => {
          const payload = parsePayload(item.payload);
          const actionableFollow = item.type === 'follow_request' && payload.from_user_id;
          const actionableGroup = ['group_invitation', 'group_join_request'].includes(item.type)
            && (payload.request_id || payload.invitation_id);
          return (
            <li key={item.id} className={`notification-item ${item.is_read ? '' : 'notification-unread'}`}>
              <div>
                <strong>{labels[item.type] || item.type.replaceAll('_', ' ')}</strong>
                {payload.group_id && <p className="muted">Group: {payload.group_id}</p>}
                {payload.from_user_id && <Link href={`/profile/${payload.from_user_id}`}>View user</Link>}
              </div>
              <div className="button-row">
                {(actionableFollow || actionableGroup) && (
                  <>
                    <button className="button-primary" disabled={busy === item.id} onClick={() => decide(item, 'accept')}>Accept</button>
                    <button className="button-secondary" disabled={busy === item.id} onClick={() => decide(item, 'decline')}>Decline</button>
                  </>
                )}
                {!item.is_read && <button className="button-secondary" onClick={() => markRead(item.id)}>Mark read</button>}
              </div>
            </li>
          );
        })}
      </ul>
    </div>
  );
}
