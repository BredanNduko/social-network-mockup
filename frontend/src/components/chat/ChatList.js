import { useState } from "react";
import { mediaUrl } from "../../lib/api";

export default function ChatList({
  people,
  loading,
  activeConversation,
  unreadCounts,
  onSelect,
}) {
  const [query, setQuery] = useState("");
  const filteredPeople = people.filter((user) =>
    `${user.first_name} ${user.last_name} ${user.nickname || ""}`
      .toLowerCase()
      .includes(query.toLowerCase()),
  );

  return (
    <aside className="chat-sidebar">
      <div className="chat-sidebar-heading">
        <h2>People</h2>
        <span className="chat-count">{people.length}</span>
      </div>
      <form
        className="chat-search"
        onSubmit={(event) => event.preventDefault()}
      >
        <input
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="Search people..."
          aria-label="Search people"
        />
      </form>
      {loading && <p className="muted">Loading people...</p>}
      {!loading && filteredPeople.length === 0 && (
        <p className="muted">No people found.</p>
      )}
      <ul className="chat-conversation-list">
        {filteredPeople.map((user) => (
          <li key={user.id}>
            <button
              className={`chat-conversation ${activeConversation?.type === "private" && String(activeConversation.userId) === String(user.id) ? "chat-conversation-active" : ""}`}
              onClick={() => onSelect(user)}
            >
              {user.avatar_path ? (
                <img
                  className="chat-avatar"
                  src={mediaUrl(user.avatar_path)}
                  alt=""
                />
              ) : (
                <span className="chat-avatar chat-avatar-placeholder">
                  {user.first_name?.[0] || "?"}
                </span>
              )}
              <span className="chat-conversation-copy">
                <strong>
                  {user.first_name} {user.last_name}
                </strong>
                <small>{user.last_message || "Start a conversation"}</small>
              </span>
              <span className="chat-conversation-meta">
                {unreadCounts[`private:${user.id}`] > 0 && (
                  <b>{unreadCounts[`private:${user.id}`]}</b>
                )}
              </span>
            </button>
          </li>
        ))}
      </ul>
    </aside>
  );
}
