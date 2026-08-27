import { useEffect, useState } from 'react';
import { useRouter } from 'next/router';
import GroupInviteModal from '../../components/groups/GroupInviteModal';
import EventCard from '../../components/groups/EventCard';
import CreateEventForm from '../../components/groups/CreateEventForm';
import CreatePostForm from '../../components/posts/CreatePostForm';
import PostCard from '../../components/posts/PostCard';
import GroupChatWindow from '../../components/chat/GroupChatWindow';
import { api } from '../../lib/api';
import styles from '../../styles/Groups.module.css';

export default function GroupDetailPage() {
  const router = useRouter();
  const { id } = router.query;
  const [group, setGroup] = useState(null);
  const [posts, setPosts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [showInvite, setShowInvite] = useState(false);
  const [showEventForm, setShowEventForm] = useState(false);

  useEffect(() => {
    if (!id) return;
    loadGroup(id);
  }, [id]);

  async function loadGroup(groupId) {
    setLoading(true);
    setError(null);
    try {
      const data = await api.get(`/api/groups/${groupId}`);
      const base = {
        ...data.group,
        memberCount: data.member_count,
        isMember: data.is_member,
        members: [],
        events: [],
      };

      if (data.is_member) {
        const [memberData, eventData, postData] = await Promise.all([
          api.get(`/api/groups/${groupId}/members`),
          api.get(`/api/groups/${groupId}/events`),
          api.get(`/api/groups/${groupId}/posts`),
        ]);
        base.members = memberData.members || [];
        base.events = eventData.events || [];
        setPosts(postData.posts || postData.data || postData || []);
      } else {
        setPosts([]);
      }
      setGroup(base);
    } catch (err) {
      setError(err.message || 'Could not load this group.');
    } finally {
      setLoading(false);
    }
  }

  async function requestJoin() {
    try {
      await api.post(`/api/groups/${id}/join`);
      setGroup((current) => current ? { ...current, isPending: true } : current);
    } catch (err) {
      setError(err.message || 'Could not send the join request.');
    }
  }

  function handleEventCreated(event) {
    setGroup((current) => current ? { ...current, events: [event, ...(current.events || [])] } : current);
    setShowEventForm(false);
  }

  function handlePostCreated(post) {
    setPosts((current) => [post, ...current]);
  }

  if (loading) return <div className={styles.page}><p>Loading group...</p></div>;
  if (error) return <div className={styles.page}><p className={styles.errorText}>{error}</p></div>;
  if (!group) return null;

  return (
    <div className={styles.page}>
      <div className={styles.pageHeader}>
        <div>
          <p className="eyebrow">Group</p>
          <h1>{group.title}</h1>
          <p className={styles.cardDescription}>{group.description}</p>
          <p className={styles.memberCount}>{group.memberCount || 0} members</p>
        </div>
        {group.isMember ? (
          <button onClick={() => setShowInvite(true)} className={styles.buttonPrimary}>Invite people</button>
        ) : (
          <button onClick={requestJoin} className={styles.buttonPrimary} disabled={group.isPending}>
            {group.isPending ? 'Request pending' : 'Request to join'}
          </button>
        )}
      </div>

      {showInvite && <GroupInviteModal groupId={id} onClose={() => setShowInvite(false)} />}

      {!group.isMember ? (
        <section className={styles.section}>
          <h2>Private group area</h2>
          <p className={styles.cardDescription}>Join the group to see members, posts, events and the group chat.</p>
        </section>
      ) : (
        <>
          <section className={styles.section}>
            <h2>Members ({group.memberCount || 0})</h2>
            <ul className={styles.userList}>
              {group.members.map((member) => (
                <li key={member.user_id} className={styles.userRow}>
                  <span>{member.user?.first_name || member.user_id} {member.user?.last_name || ''}</span>
                  <span className={styles.badgeMember}>{member.role}</span>
                </li>
              ))}
            </ul>
          </section>

          <section className={styles.section}>
            <div className={styles.pageHeader}>
              <h2>Group posts</h2>
            </div>
            <CreatePostForm groupId={id} onPostCreated={handlePostCreated} />
            {posts.length === 0 ? <p className="muted">No group posts yet.</p> : posts.map((post) => <PostCard key={post.id} post={post} />)}
          </section>

          <section className={styles.section}>
            <div className={styles.pageHeader}>
              <h2>Events</h2>
              <button onClick={() => setShowEventForm((value) => !value)} className={styles.buttonSecondary}>
                {showEventForm ? 'Close' : 'Create event'}
              </button>
            </div>
            {showEventForm && <CreateEventForm groupId={id} onCreated={handleEventCreated} onCancel={() => setShowEventForm(false)} />}
            <div className={styles.grid}>
              {(group.events || []).length === 0 && <p className="muted">No events yet.</p>}
              {(group.events || []).map((event) => <EventCard key={event.id} event={event} />)}
            </div>
          </section>

          <section className={styles.section}>
            <h2>Group chat</h2>
            <GroupChatWindow group={group} />
          </section>
        </>
      )}
    </div>
  );
}
