import { useState } from "react";
import styles from "../styles/Groups.module.css";

// Spec: event needs title, description, day/time.
// Assumes POST /api/groups/:id/events -> returns the created event.
export default function CreateEventForm({ groupId, onCreated, onCancel }) {
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [dayTime, setDayTime] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState(null);

  async function handleSubmit(e) {
    e.preventDefault();
    if (!title.trim() || !dayTime) {
      setError("Title and date/time are required.");
      return;
    }

    setSubmitting(true);
    setError(null);
    try {
      const { apiFetch } = await import("../lib/api");
      const event = await apiFetch(`/api/groups/${groupId}/events`, {
        method: "POST",
        body: JSON.stringify({ title, description, dayTime }),
      });
      onCreated(event);
      setTitle("");
      setDescription("");
      setDayTime("");
    } catch (err) {
      setError(err.message || "Could not create the event.");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} className={styles.form}>
      <label className={styles.label}>
        Event title
        <input
          type="text"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          className={styles.input}
        />
      </label>

      <label className={styles.label}>
        Description
        <textarea
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          className={styles.textarea}
        />
      </label>

      <label className={styles.label}>
        Date & time
        <input
          type="datetime-local"
          value={dayTime}
          onChange={(e) => setDayTime(e.target.value)}
          className={styles.input}
        />
      </label>

      {error && <p className={styles.errorText}>{error}</p>}

      <div className={styles.formActions}>
        <button type="submit" disabled={submitting} className={styles.buttonPrimary}>
          {submitting ? "Creating…" : "Create event"}
        </button>
        {onCancel && (
          <button type="button" onClick={onCancel} className={styles.buttonSecondary}>
            Cancel
          </button>
        )}
      </div>
    </form>
  );
}