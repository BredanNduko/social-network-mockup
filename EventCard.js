import { useState } from "react";
import styles from "../styles/Groups.module.css";

// Spec: event has title, description, day/time, and at least 2 RSVP options
// (Going / Not going). Assumes POST /api/events/:id/rsvp { status }.
export default function EventCard({ event }) {
  const [status, setStatus] = useState(event.userStatus || null);
  const [updating, setUpdating] = useState(false);

  async function handleRsvp(newStatus) {
    setUpdating(true);
    try {
      const { apiFetch } = await import("../lib/api");
      await apiFetch(`/api/events/${event.id}/rsvp`, {
        method: "POST",
        body: JSON.stringify({ status: newStatus }),
      });
      setStatus(newStatus);
    } catch (err) {
      // Keep it simple for now - surface a basic alert; swap for a toast later.
      alert(err.message || "Could not update your RSVP.");
    } finally {
      setUpdating(false);
    }
  }

  return (
    <div className={styles.eventCard}>
      <h4>{event.title}</h4>
      <p className={styles.eventTime}>{new Date(event.dayTime).toLocaleString()}</p>
      <p>{event.description}</p>

      <div className={styles.rsvpRow}>
        <button
          disabled={updating}
          onClick={() => handleRsvp("going")}
          className={status === "going" ? styles.buttonPrimary : styles.buttonSecondary}
        >
          Going
        </button>
        <button
          disabled={updating}
          onClick={() => handleRsvp("not_going")}
          className={status === "not_going" ? styles.buttonPrimary : styles.buttonSecondary}
        >
          Not going
        </button>
      </div>
    </div>
  );
}