import { useState } from 'react';
import ChatList from '../../components/chat/ChatList';
import ChatWindow from '../../components/chat/ChatWindow';

export default function ChatPage() {
  const [activeUser, setActiveUser] = useState(null);

  return (
    <div>
      <h1>Chat</h1>

      <div
        style={{
          display: 'grid',
          gridTemplateColumns: '280px 1fr',
          minHeight: '500px',
        }}
      >
        <ChatList
          activeUserId={activeUser?.id}
          onSelectConversation={setActiveUser}
        />

        <ChatWindow user={activeUser} />
      </div>
    </div>
  );
}