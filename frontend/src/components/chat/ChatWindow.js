import { useCallback, useEffect, useState } from 'react';
import { api } from '../../lib/api';
import { useSocket } from '../../context/SocketContext';
import MessageInput from './MessageInput';

export default function ChatWindow({ user }) {
  const { lastMessage, sendMessage, connected } = useSocket();

  const [messages, setMessages] = useState([]);
  const [loading, setLoading] = useState(false);

  const loadMessages = useCallback(async () => {
    if (!user?.id) return;

    setLoading(true);

    try {
      const res = await api.get(`/api/messages/${user.id}`);
      setMessages(res?.data || []);
    } catch (error) {
      console.error('Failed to load messages:', error);
    } finally {
      setLoading(false);
    }
  }, [user?.id]);

  useEffect(() => {
    loadMessages();
  }, [loadMessages]);

  useEffect(() => {
    if (!lastMessage || !user?.id) return;

    if (
      lastMessage.type !== 'message' &&
      lastMessage.type !== 'new_message'
    ) {
      return;
    }

    const message = lastMessage.data || lastMessage.message;

    if (!message) return;

    const senderId = message.sender_id || message.sender?.id;
    const receiverId = message.receiver_id || message.recipient_id;

    if (senderId === user.id || receiverId === user.id) {
      setMessages((previous) => {
        if (previous.some((item) => item.id === message.id)) {
          return previous;
        }

        return [...previous, message];
      });
    }
  }, [lastMessage, user?.id]);

  const handleSend = async (content) => {
    if (!user?.id) return false;

    const message = {
      type: 'message',
      receiver_id: user.id,
      content,
    };

    return sendMessage(message);
  };

  if (!user) {
    return <section>Select a conversation.</section>;
  }

  return (
    <section>
      <header>
        <h2>
          {user.first_name} {user.last_name}
        </h2>

        <small>
          {connected ? 'Connected' : 'Connecting...'}
        </small>
      </header>

      <div>
        {loading ? (
          <p>Loading messages...</p>
        ) : messages.length === 0 ? (
          <p>No messages yet.</p>
        ) : (
          messages.map((message) => (
            <article key={message.id}>
              <p>{message.content}</p>
              {message.created_at && (
                <small>{message.created_at}</small>
              )}
            </article>
          ))
        )}
      </div>

      <MessageInput
        onSend={handleSend}
        disabled={!connected}
      />
    </section>
  );
}