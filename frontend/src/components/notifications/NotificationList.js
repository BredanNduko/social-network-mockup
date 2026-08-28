import { useState } from "react";
import Link from "next/link";
import { api } from "../../lib/api";
import { useNotifications } from "../../context/NotificationContext";

const labels = {
  follow_request: "Follow request",
  follow_accepted: "Your follow request was accepted",
  group_invitation: "Group invitation",
  group_join_request: "Group join request",
  group_join_request_accepted: "Your group request was accepted",
  group_join_request_declined: "Your group request was declined",
  group_event: "A new group event was created",
};

function parsePayload(payload) {
  try {
    return JSON.parse(payload || "{}");
  } catch {
    return {};
  }
}

export default function NotificationList() {
  const { notifications, markRead, markAllRead } = useNotifications();
  const [busy, setBusy] = useState(null);
  const [dismissed, setDismissed] = useState([]);
  const [actionError, setActionError] = useState(null);

  async function read(id) {
    setActionError(null);
    try {
      await markRead(id);
    } catch (err) {
      setActionError(err.message || "Could not mark notification as read.");
    }
  }

  async function decide(item, action) {
    const payload = parsePayload(item.payload);
    if (!payload.request_id && !payload.invitation_id && !payload.from_user_id)
      return;

    setBusy(item.id);
    setActionError(null);
    try {
      if (item.type === "follow_request") {
        await api.post(`/api/follow/${payload.from_user_id}/${action}`);
      } else {
        const invitationId = payload.request_id || payload.invitation_id;
        await api.patch(`/api/groups/invitations/${invitationId}`, { action });
      }
      await markRead(item.id);
    } catch (err) {
      if (err.status === 404) {
        try {
          await markRead(item.id);
        } catch (_) {}
        setDismissed((current) => [...current, item.id]);
      } else {
        setActionError(err.message || "Could not update this request.");
      }
    } finally {
      setBusy(null);
    }
  }

  const visibleNotifications = notifications.filter(
    (item) => !item.is_read && !dismissed.includes(item.id),
  );

  if (visibleNotifications.length === 0) {
    return (
      <div className="list-card">
        <p className="muted">You have no notifications.</p>
      </div>
    );
  }

  return (
    <div className="notification-list">
      <div className="notification-toolbar">
        <strong>
          {visibleNotifications.length} notification
          {visibleNotifications.length === 1 ? "" : "s"}
        </strong>
        <button
          className="button-secondary"
          onClick={async () => {
            setActionError(null);
            try {
              await markAllRead();
            } catch (err) {
              setActionError(
                err.message || "Could not mark notifications as read.",
              );
            }
          }}
        >
          Mark all as read
        </button>
      </div>
      {actionError && (
        <p className="error-message" role="alert">
          {actionError}
        </p>
      )}
      <ul className="clean-list">
        {visibleNotifications.map((item) => {
          const payload = parsePayload(item.payload);
          const actionableFollow =
            item.type === "follow_request" && payload.from_user_id;
          const actionableGroup =
            ["group_invitation", "group_join_request"].includes(item.type) &&
            (payload.request_id || payload.invitation_id);
          return (
            <li
              key={item.id}
              className={`notification-item ${item.is_read ? "" : "notification-unread"}`}
            >
              <div>
                <strong>
                  {labels[item.type] || item.type.replaceAll("_", " ")}
                </strong>
                {payload.group_id && (
                  <p className="muted">
                    Group: {payload.group_title || payload.group_id}
                  </p>
                )}
                {item.type === "group_invitation" &&
                  payload.invited_by_name && (
                    <p className="muted">
                      Invited by {payload.invited_by_name}
                    </p>
                  )}
                {item.type === "group_join_request" &&
                  payload.requested_by_name && (
                    <p className="muted">
                      Requested by {payload.requested_by_name}
                    </p>
                  )}
                {payload.from_user_id && (
                  <Link href={`/profile/${payload.from_user_id}`}>
                    View user
                  </Link>
                )}
              </div>
              <div className="button-row">
                {(actionableFollow || actionableGroup) && (
                  <>
                    <button
                      className="button-primary"
                      disabled={busy === item.id}
                      onClick={() => decide(item, "accept")}
                    >
                      Accept
                    </button>
                    <button
                      className="button-secondary"
                      disabled={busy === item.id}
                      onClick={() => decide(item, "decline")}
                    >
                      Decline
                    </button>
                  </>
                )}
                {!item.is_read && (
                  <button
                    className="button-secondary"
                    onClick={() => read(item.id)}
                  >
                    Mark read
                  </button>
                )}
              </div>
            </li>
          );
        })}
      </ul>
    </div>
  );
}
