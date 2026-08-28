import { useEffect, useState } from "react";
import ChatList from "../../components/chat/ChatList";
import ChatWindow from "../../components/chat/ChatWindow";
import GroupChatWindow from "../../components/chat/GroupChatWindow";
import { api } from "../../lib/api";
import { useSocket } from "../../context/SocketContext";
import { useAuth } from "../../context/AuthContext";
import { useRouter } from "next/router";

const privateKey = (id) => `private:${id}`;
const groupKey = (id) => `group:${id}`;

export default function ChatPage() {
  const { connected, sendMessage, subscribe } = useSocket();
  const { user } = useAuth();
  const router = useRouter();
  const [mode, setMode] = useState("private");
  const [activeConversation, setActiveConversation] = useState(null);
  const [people, setPeople] = useState([]);
  const [groups, setGroups] = useState([]);
  const [histories, setHistories] = useState({});
  const [loadingKeys, setLoadingKeys] = useState({});
  const [errors, setErrors] = useState({});
  const [unreadCounts, setUnreadCounts] = useState({});
  const [peopleLoading, setPeopleLoading] = useState(true);
  const [groupsLoading, setGroupsLoading] = useState(false);
  const [groupQuery, setGroupQuery] = useState("");

  useEffect(() => {
    api
      .get("/api/chat/people")
      .then((data) => setPeople(data.people || []))
      .catch((err) =>
        setErrors((current) => ({
          ...current,
          people: err.message || "Could not load people.",
        })),
      )
      .finally(() => setPeopleLoading(false));
  }, []);

  useEffect(() => {
    if (!router.isReady || !router.query.user || people.length === 0) return;
    const person = people.find(
      (item) => String(item.id) === String(router.query.user),
    );
    if (person) selectConversation(person);
  }, [people, router.isReady, router.query.user]);

  useEffect(
    () =>
      subscribe((envelope) => {
        if (
          envelope.type !== "private_message" &&
          envelope.type !== "group_message"
        )
          return;
        const message = envelope.data;
        const key =
          envelope.type === "group_message"
            ? groupKey(message.group_id)
            : privateKey(
                message.sender_id === String(user?.id)
                  ? message.recipient_id
                  : message.sender_id,
              );
        setHistories((current) => ({
          ...current,
          [key]: [
            ...(current[key] || []).filter((item) => item.id !== message.id),
            message,
          ],
        }));
        if (envelope.type === "private_message") {
          const personId =
            message.sender_id === String(user?.id)
              ? message.recipient_id
              : message.sender_id;
          setPeople((current) =>
            current.map((person) =>
              String(person.id) === String(personId)
                ? {
                    ...person,
                    last_message: message.content,
                    last_message_at: message.created_at,
                  }
                : person,
            ),
          );
        }
        if (!activeConversation || conversationKey(activeConversation) !== key)
          setUnreadCounts((current) => ({
            ...current,
            [key]: (current[key] || 0) + 1,
          }));
      }),
    [activeConversation, subscribe, user?.id],
  );

  function conversationKey(conversation) {
    return conversation.type === "private"
      ? privateKey(conversation.userId)
      : groupKey(conversation.groupId);
  }

  async function loadGroups() {
    setGroupsLoading(true);
    try {
      const data = await api.get("/api/groups");
      setGroups((data.groups || []).filter((item) => item.is_member));
    } catch (err) {
      setErrors((current) => ({
        ...current,
        groups: err.message || "Could not load your groups.",
      }));
    } finally {
      setGroupsLoading(false);
    }
  }

  function showPeople() {
    setMode("private");
    setActiveConversation(null);
  }
  async function showGroups() {
    setMode("group");
    setActiveConversation(null);
    if (groups.length === 0) await loadGroups();
  }

  async function selectConversation(value) {
    const conversation = value.type
      ? value
      : { type: "private", userId: String(value.id) };
    setMode(conversation.type === "group" ? "group" : "private");
    setActiveConversation(conversation);
    const key = conversationKey(conversation);
    setUnreadCounts((current) => ({ ...current, [key]: 0 }));
    if (histories[key] || loadingKeys[key]) return;
    setLoadingKeys((current) => ({ ...current, [key]: true }));
    try {
      const data =
        conversation.type === "group"
          ? await api.get(`/api/chat/groups/${conversation.groupId}`)
          : await api.get(`/api/chat/private/${conversation.userId}`);
      setHistories((current) => ({ ...current, [key]: data.messages || [] }));
    } catch (err) {
      setErrors((current) => ({
        ...current,
        [key]: err.message || "Could not load conversation.",
      }));
    } finally {
      setLoadingKeys((current) => ({ ...current, [key]: false }));
    }
  }

  async function send(content) {
    if (!activeConversation) return;
    const key = conversationKey(activeConversation);
    try {
      if (connected)
        sendMessage(
          activeConversation.type === "group"
            ? {
                type: "group_message",
                group_id: String(activeConversation.groupId),
                content,
              }
            : {
                type: "private_message",
                recipient_id: String(activeConversation.userId),
                content,
              },
        );
      else {
        const message =
          activeConversation.type === "group"
            ? await api.post(`/api/chat/groups/${activeConversation.groupId}`, {
                content,
              })
            : await api.post("/api/chat/private", {
                recipient_id: String(activeConversation.userId),
                content,
              });
        setHistories((current) => ({
          ...current,
          [key]: [...(current[key] || []), message],
        }));
      }
    } catch (err) {
      setErrors((current) => ({
        ...current,
        [key]: err.message || "Could not send the message.",
      }));
    }
  }

  const activeKey = activeConversation && conversationKey(activeConversation);
  const recipient =
    activeConversation?.type === "private"
      ? people.find(
          (person) => String(person.id) === String(activeConversation.userId),
        )
      : null;
  const group =
    activeConversation?.type === "group"
      ? groups.find(
          (item) => String(item.id) === String(activeConversation.groupId),
        )
      : null;
  const visibleGroups = groups.filter((item) =>
    item.title.toLowerCase().includes(groupQuery.toLowerCase()),
  );

  return (
    <main className="content-column chat-page">
      <div className="page-heading">
        <p className="eyebrow">Messages</p>
        <h1>Chat</h1>
      </div>
      <div className="chat-tabs" role="tablist" aria-label="Chat type">
        <button
          className={mode === "private" ? "chat-tab-active" : "chat-tab"}
          onClick={showPeople}
          aria-selected={mode === "private"}
        >
          People
        </button>
        <button
          className={mode === "group" ? "chat-tab-active" : "chat-tab"}
          onClick={showGroups}
          aria-selected={mode === "group"}
        >
          Group rooms
        </button>
      </div>
      {mode === "private" ? (
        <div
          className={`chat-layout ${activeConversation ? "chat-layout-mobile-active" : ""}`}
        >
          <ChatList
            people={people}
            loading={peopleLoading}
            activeConversation={activeConversation}
            unreadCounts={unreadCounts}
            onSelect={selectConversation}
          />
          <ChatWindow
            recipient={recipient}
            messages={histories[activeKey] || []}
            loading={loadingKeys[activeKey]}
            error={errors[activeKey] || errors.people}
            connected={connected}
            onSend={send}
            onBack={showPeople}
          />
        </div>
      ) : (
        <div
          className={`chat-layout ${activeConversation ? "chat-layout-mobile-active" : ""}`}
        >
          <aside className="chat-sidebar">
            <div className="chat-sidebar-heading">
              <h2>My groups</h2>
              <span className="chat-count">{groups.length}</span>
            </div>
            <input
              className="chat-search"
              value={groupQuery}
              onChange={(event) => setGroupQuery(event.target.value)}
              placeholder="Search groups..."
              aria-label="Search groups"
            />
            {groupsLoading && <p className="muted">Loading groups...</p>}
            {errors.groups && <p className="error-message">{errors.groups}</p>}
            {!groupsLoading && visibleGroups.length === 0 && (
              <p className="muted">No groups found.</p>
            )}
            <ul className="chat-conversation-list">
              {visibleGroups.map((item) => (
                <li key={item.id}>
                  <button
                    className={`chat-conversation ${activeConversation?.type === "group" && String(activeConversation.groupId) === String(item.id) ? "chat-conversation-active" : ""}`}
                    onClick={() =>
                      selectConversation({ type: "group", groupId: item.id })
                    }
                  >
                    <span className="chat-avatar chat-avatar-placeholder">
                      {item.title?.[0] || "?"}
                    </span>
                    <span className="chat-conversation-copy">
                      <strong>{item.title}</strong>
                      <small>{item.member_count || 0} members</small>
                    </span>
                    {unreadCounts[groupKey(item.id)] > 0 && (
                      <b>{unreadCounts[groupKey(item.id)]}</b>
                    )}
                  </button>
                </li>
              ))}
            </ul>
          </aside>
          <GroupChatWindow
            group={group}
            messages={histories[activeKey] || []}
            loading={loadingKeys[activeKey]}
            error={errors[activeKey] || errors.groups}
            connected={connected}
            onSend={send}
            onBack={showGroups}
          />
        </div>
      )}
    </main>
  );
}
