import { useState } from "react";
import styles from "../styles/Groups.module.css";

// Spec requires: title + description given by the creator.
// onCreated(group) is called with the new group after a successful POST.
export default function CreateGroupForm({ onCreated, onCancel }) {
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState(null);

  async function handleSubmit(e) {
    e.preventDefault();
    if (!title.trim() || !description.trim()) {
      setError("Title and description are both required.");
      return;
    }

    setSubmitting(true);
    setError(null);

    try {
      const { apiFetch } = await import("../lib/api");
      const newGroup = await apiFetch("/api/groups", {
        method: "POST",
        body: JSON.stringify({ title, description }),
      });
      onCreated(newGroup);
      setTitle("");
      setDescription("");
    } catch (err) {
      setError(err.message || "Could not create the group. Try again.");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} className={styles.form}>
      <label className={styles.label}>
        Group title
        <input
          type="text"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          className={styles.input}
          placeholder="e.g. Kisumu Go Developers"
        />
      </label>

      <label className={styles.label}>
        Description
        <textarea
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          className={styles.textarea}
          placeholder="What is this group about?"
        />
      </label>

      {error && <p className={styles.errorText}>{error}</p>}

      <div className={styles.formActions}>
        <button type="submit" disabled={submitting} className={styles.buttonPrimary}>
          {submitting ? "Creating…" : "Create group"}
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