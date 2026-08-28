import { useState } from "react";
import { api } from "../../lib/api";
import styles from "../../styles/Groups.module.css";

export default function CreateGroupForm({ onCreated, onCancel }) {
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [privacy, setPrivacy] = useState("public");
  const [image, setImage] = useState(null);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState(null);

  async function handleSubmit(event) {
    event.preventDefault();
    if (!title.trim() || !description.trim()) {
      setError("Title and description are both required.");
      return;
    }
    setSubmitting(true);
    setError(null);
    try {
      const formData = new FormData();
      formData.append("title", title.trim());
      formData.append("description", description.trim());
      formData.append("privacy", privacy);
      if (image) formData.append("image", image);
      const newGroup = await api.post("/api/groups", formData);
      onCreated(newGroup);
      setTitle("");
      setDescription("");
      setPrivacy("public");
      setImage(null);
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
          onChange={(event) => setTitle(event.target.value)}
          className={styles.input}
        />
      </label>
      <label className={styles.label}>
        Description
        <textarea
          value={description}
          onChange={(event) => setDescription(event.target.value)}
          className={styles.textarea}
        />
      </label>
      <label className={styles.label}>
        Privacy
        <select
          value={privacy}
          onChange={(event) => setPrivacy(event.target.value)}
          className={styles.input}
        >
          <option value="public">Public</option>
          <option value="private">Private</option>
        </select>
      </label>
      <label className={styles.label}>
        Group image
        <input
          type="file"
          accept="image/jpeg,image/png,image/gif"
          onChange={(event) => setImage(event.target.files[0] || null)}
          className={styles.input}
        />
      </label>
      {error && <p className={styles.errorText}>{error}</p>}
      <div className={styles.formActions}>
        <button
          type="submit"
          disabled={submitting}
          className={styles.buttonPrimary}
        >
          {submitting ? "Creating..." : "Create group"}
        </button>
        {onCancel && (
          <button
            type="button"
            onClick={onCancel}
            className={styles.buttonSecondary}
          >
            Cancel
          </button>
        )}
      </div>
    </form>
  );
}
