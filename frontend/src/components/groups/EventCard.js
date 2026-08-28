import { useState } from "react";
import { api } from "../../lib/api";
import styles from "../../styles/Groups.module.css";

export default function EventCard({ event }) {
  const [response, setResponse] = useState(event.user_response || null);
  const [updating, setUpdating] = useState(false);

  async function handleResponse(value) {
    setUpdating(true);
    try {
      await api.post(`/api/events/${event.id}/rsvp`, { response: value });
      setResponse(value);
    } catch (err) {
      window.alert(err.message || "Could not update your response.");
    } finally {
      setUpdating(false);
    }
  }

  return (
    <div className={styles.eventCard}>
      <h4>{event.title}</h4>
      <p className={styles.eventTime}>
        {new Date(event.event_time).toLocaleString()}
      </p>
      <p>{event.description}</p>
      <p className={styles.eventTime}>{event.going_count || 0} going</p>
      <div className={styles.rsvpRow}>
        <button
          disabled={updating}
          onClick={() => handleResponse("going")}
          className={
            response === "going" ? styles.buttonPrimary : styles.buttonSecondary
          }
        >
          Going
        </button>
        <button
          disabled={updating}
          onClick={() => handleResponse("not_going")}
          className={
            response === "not_going"
              ? styles.buttonPrimary
              : styles.buttonSecondary
          }
        >
          Not going
        </button>
      </div>
    </div>
  );
}
