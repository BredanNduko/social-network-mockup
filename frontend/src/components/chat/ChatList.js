import { useEffect, useState } from 'react';
import { api } from '../../lib/api';

export default function ChatList({ activeUserId, onSelectConversation }) {
  const [conversations, setConversations] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let mounted = true;

    const loadConversations = async () => {
      try {
        const res = await api.get('/api/messages');
        if (mounted) {
          setConversations(res?.data || []);
        }
      } catch (error) {
        console.error('Failed to load conversations:', error);
      } finally {
        if (mounted) setLoading(false);
      }
    };

    loadConversations();

    return () => {
      mounted = false;
    };
  }, []);

  if (loading) {
    return <p>Loading conversations...</p>;
  }

  if (conversations.length === 0) {
    return <p>No conversations yet.</p>;
  }

  return (
    <aside>
      <h2>Messages</h2>

      <ul>
        {conversations.map((conversation) => {
          const user = conversation.user || conversation.recipient;

          if (!user) return null;

          return (
            <li key={user.id}>
              <button
                type="button"
                onClick={() => onSelectConversation(user)}
                style={{
                  fontWeight:
                    activeUserId === user.id ? 'bold' : 'normal',
                }}
              >
                {user.first_name} {user.last_name}

                {conversation.unread_count > 0 && (
                  <span> ({conversation.unread_count})</span>
                )}
              </button>
            </li>
          );
        })}
      </ul>
    </aside>
  );
}