import { mediaUrl } from "../../lib/api";
import { useAuth } from "../../context/AuthContext";
import MessageInput from "./MessageInput";

export default function GroupChatWindow({
  group,
  messages,
  loading,
  error,
  connected,
  onSend,
  onBack,
}) {
  const { user } = useAuth();
  if (!group)
    return (
      <section className="chat-main chat-empty">
        <p>Select a group</p>
        <span>Choose a group room to view its conversation.</span>
      </section>
    );

  return (
    <section className="chat-main">
      <header className="chat-header">
        <button className="chat-back" onClick={onBack}>
          Back
        </button>
        {group.image_path ? (
          <img
            className="chat-avatar"
            src={mediaUrl(group.image_path)}
            alt=""
          />
        ) : (
          <span className="chat-avatar chat-avatar-placeholder">
            {group.title?.[0] || "?"}
          </span>
        )}
        <div>
          <h2>{group.title}</h2>
          <p>{group.member_count || group.memberCount || 0} members</p>
        </div>
      </header>
      {error && (
        <p className="error-message" role="alert">
          {error}
        </p>
      )}
      {loading ? (
        <p className="muted chat-loading">Loading group conversation...</p>
      ) : (
        <ul className="chat-messages">
          {messages.map((message) => (
            <li
              className={`chat-message ${String(message.sender_id) === String(user?.id) ? "chat-message-own" : "chat-message-other"}`}
              key={message.id}
            >
              <small>
                {message.sender_name || `User ${message.sender_id}`}
              </small>
              <div>{message.content}</div>
              <time>{new Date(message.created_at).toLocaleString()}</time>
            </li>
          ))}
        </ul>
      )}
      <MessageInput onSend={onSend} disabled={loading} />
      <p className="chat-status">
        {connected
          ? "New messages show up by themselves."
          : "Not live. Messages still send, but refresh to see replies."}
      </p>
    </section>
  );
}
