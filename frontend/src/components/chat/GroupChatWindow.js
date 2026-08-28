import { useEffect, useState } from "react";
import { api } from "../../lib/api";
import { useSocket } from "../../context/SocketContext";
import MessageInput from "./MessageInput";

export default function GroupChatWindow({ group }) {
  const { connected, sendMessage, subscribe } = useSocket();
  const [messages, setMessages] = useState([]);
  const [error, setError] = useState(null);

  useEffect(() => {
    if (!group) return undefined;
    setError(null);
    api
      .get(`/api/chat/groups/${group.id}`)
      .then((data) => setMessages(data.messages || []))
      .catch((err) => setError(err.message));

    return subscribe((message) => {
      if (
        message.type === "group_message" &&
        String(message.data.group_id) === String(group.id)
      ) {
        setMessages((current) =>
          current.some((existing) => existing.id === message.data.id)
            ? current
            : [...current, message.data],
        );
      }
    });
  }, [group, subscribe]);

  async function send(content) {
    setError(null);
    try {
      if (connected) {
        sendMessage({
          type: "group_message",
          group_id: String(group.id),
          content,
        });
      } else {
        const message = await api.post(`/api/chat/groups/${group.id}`, {
          content,
        });
        setMessages((current) => [...current, message]);
      }
    } catch (err) {
      setError(err.message || "Could not send the message.");
    }
  }

  if (!group)
    return <p className="muted">Select a group room to start chatting.</p>;

  return (
    <div>
      {error && (
        <p className="error-message" role="alert">
          {error}
        </p>
      )}
      <ul className="chat-messages">
        {messages.map((message) => (
          <li className="chat-message" key={message.id}>
            <strong>
              {message.sender_name || `User ${message.sender_id}`}
            </strong>
            <br />
            {message.content}
            <small className="chat-status">
              {" "}
              {new Date(message.created_at).toLocaleString()}
            </small>
          </li>
        ))}
      </ul>
      <MessageInput onSend={send} />
      <p className="chat-status">
        {connected ? "Live WebSocket connection" : "HTTP delivery"}
      </p>
    </div>
  );
}
