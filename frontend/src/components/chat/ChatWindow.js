import { mediaUrl } from "../../lib/api";
import MessageInput from "./MessageInput";

export default function ChatWindow({
  recipient,
  messages,
  loading,
  error,
  connected,
  onSend,
  onBack,
}) {
  if (!recipient)
    return (
      <section className="chat-main chat-empty">
        <p>Select a conversation</p>
        <span>Choose someone from your conversations to start chatting.</span>
      </section>
    );

  return (
    <section className="chat-main">
      <header className="chat-header">
        <button className="chat-back" onClick={onBack}>
          Back
        </button>
        {recipient.avatar_path ? (
          <img
            className="chat-avatar"
            src={mediaUrl(recipient.avatar_path)}
            alt=""
          />
        ) : (
          <span className="chat-avatar chat-avatar-placeholder">
            {recipient.first_name?.[0] || "?"}
          </span>
        )}
        <div>
          <h2>
            {recipient.first_name} {recipient.last_name}
          </h2>
          {recipient.nickname && <p>@{recipient.nickname}</p>}
        </div>
      </header>
      {error && (
        <p className="error-message" role="alert">
          {error}
        </p>
      )}
      {loading ? (
        <p className="muted chat-loading">Loading conversation...</p>
      ) : (
        <ul className="chat-messages">
          {messages.map((message) => (
            <li
              className={`chat-message ${String(message.sender_id) === String(recipient.id) ? "chat-message-other" : "chat-message-own"}`}
              key={message.id}
            >
              <small>
                {String(message.sender_id) === String(recipient.id)
                  ? `${recipient.first_name}`
                  : "You"}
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
