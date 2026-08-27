import { useEffect, useState } from 'react';
import { api } from '../../lib/api';
import { useSocket } from '../../context/SocketContext';
import MessageInput from './MessageInput';

export default function ChatWindow({ recipient }) {
  const { connected, sendMessage, subscribe } = useSocket();
  const [messages, setMessages] = useState([]);
  const [error, setError] = useState(null);

  useEffect(() => {
    if (!recipient) return undefined;
    setError(null);
    api.get(`/api/chat/private/${recipient.id}`)
      .then((data) => setMessages(data.messages || []))
      .catch((err) => setError(err.message));

    return subscribe((message) => {
      if (message.type !== 'private_message') return;
      const item = message.data;
      if (item.sender_id === String(recipient.id) || item.recipient_id === String(recipient.id)) {
        setMessages((current) => current.some((existing) => existing.id === item.id) ? current : [...current, item]);
      }
    });
  }, [recipient, subscribe]);

  async function send(content) {
    setError(null);
    try {
      if (connected) {
        sendMessage({ type: 'private_message', recipient_id: String(recipient.id), content });
      } else {
        const message = await api.post('/api/chat/private', { recipient_id: String(recipient.id), content });
        setMessages((current) => [...current, message]);
      }
    } catch (err) {
      setError(err.message || 'Could not send the message.');
    }
  }

  if (!recipient) return <section className="chat-panel"><p className="muted">Select a person to start chatting.</p></section>;

  return (
    <section className="chat-panel">
      <h2>Chat with {recipient.first_name} {recipient.last_name}</h2>
      {error && <p className="error-message" role="alert">{error}</p>}
      <ul className="chat-messages">
        {messages.map((message) => <li className="chat-message" key={message.id}>{message.content}</li>)}
      </ul>
      <MessageInput onSend={send} />
      <p className="chat-status">{connected ? 'Live WebSocket connection' : 'HTTP delivery'}</p>
    </section>
  );
}
