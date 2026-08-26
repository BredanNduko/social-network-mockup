import { useEffect, useState } from "react";
import { useRouter } from "next/router";
import GroupInviteModal from "../../components/GroupInviteModal";
import EventCard from "../../components/EventCard";
import CreateEventForm from "../../components/CreateEventForm";
import styles from "../../styles/Groups.module.css";

// Spec: group detail shows title/description, members, group posts
// (owned by the "posts" person on your team, not built here), and events.
// Assumes GET /api/groups/:id -> { id, title, description, creatorId,
// members: [...], events: [...] } and that the current user's id is
// available via GET /api/me (adjust to however your team handles auth).
export default function GroupDetailPage() {
  const router = useRouter();
  const { id } = router.query;

  const [group, setGroup] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [showInvite, setShowInvite] = useState(false);
  const [showEventForm, setShowEventForm] = useState(false);
  const [currentUserId, setCurrentUserId] = useState(null);

  useEffect(() => {
    if (!id) return;
    loadGroup();
    loadCurrentUser();
  }, [id]);

  async function loadGroup() {
    setLoading(true);
    setError(null);
    try {
      const { apiFetch } = await import("../../lib/api");
      const data = await apiFetch(`/api/groups/${id}`);
      setGroup(data);
    } catch (err) {
      setError(err.message || "Could not load this group.");
    } finally {
      setLoading(false);
    }
  }

  async function loadCurrentUser() {
    try {
      const { apiFetch } = await import("../../lib/api");
      const me = await apiFetch("/api/me");
      setCurrentUserId(me.id);
    } catch {
      // not logged in, or endpoint differs - fine to ignore here
    }
  }

  function handleEventCreated(event) {
    setGroup((prev) => ({ ...prev, events: [event, ...(prev.events || [])] }));
    setShowEventForm(false);
  }

  if (loading) return <div className={styles.page}><p>Loading group…</p></div>;
  if (error) return <div className={styles.page}><p className={styles.errorText}>{error}</p></div>;
  if (!group) return null;

  const isMember = group.members?.some((m) => m.id === currentUserId);

  return (
    <div className={styles.page}>
      <div className={styles.pageHeader}>
        <div>
          <h1>{group.title}</h1>
          <p className={styles.cardDescription}>{group.description}</p>
        </div>
        {isMember && (
          <button onClick={() => setShowInvite(true)} className={styles.buttonPrimary}>
            Invite people
          </button>
        )}
      </div>

      {showInvite && (
        <GroupInviteModal groupId={id} onClose={() => setShowInvite(false)} />
      )}

      <section className={styles.section}>
        <h2>Members ({group.members?.length || 0})</h2>
        <ul className={styles.userList}>
          {group.members?.map((m) => (
            <li key={m.id} className={styles.userRow}>
              {m.firstName} {m.lastName}
            </li>
          ))}
        </ul>
      </section>

      <section className={styles.section}>
        <div className={styles.pageHeader}>
          <h2>Events</h2>
          {isMember && (
            <button onClick={() => setShowEventForm((v) => !v)} className={styles.buttonSecondary}>
              {showEventForm ? "Close" : "Create event"}
            </button>
          )}
        </div>

        {showEventForm && (
          <CreateEventForm
            groupId={id}
            onCreated={handleEventCreated}
            onCancel={() => setShowEventForm(false)}
          />
        )}

        <div className={styles.grid}>
          {(group.events || []).length === 0 && <p>No events yet.</p>}
          {(group.events || []).map((event) => (
            <EventCard key={event.id} event={event} />
          ))}
        </div>
      </section>

      {/* Group posts feed goes here - hand off to whoever owns posts on your team */}
    </div>
  );
}