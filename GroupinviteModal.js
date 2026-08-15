import { useState } from "react";
import styles from "../styles/Groups.module.css";

// Spec: members of a group can invite other users; invited users must accept.
// Assumes GET /api/users/search?q= for finding users, and
// POST /api/groups/:id/invite {userId} to send the invite.
export default function GroupInviteModal({ groupId, onClose, onInvited }) {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState([]);
  const [searching, setSearching] = useState(false);
  const [invitedIds, setInvitedIds] = useState([]);
  const [error, setError] = useState(null);

  async function handleSearch(e) {
    e.preventDefault();
    if (!query.trim()) return;

    setSearching(true);
    setError(null);
    try {
      const { apiFetch } = await import("../lib/api");
      const users = await apiFetch(`/api/users/search?q=${encodeURIComponent(query)}`);
      setResults(users);
    } catch (err) {
      setError(err.message || "Search failed.");
    } finally {
      setSearching(false);
    }
  }

  async function handleInvite(userId) {
    try {
      const { apiFetch } = await import("../lib/api");
      await apiFetch(`/api/groups/${groupId}/invite`, {
        method: "POST",
        body: JSON.stringify({ userId }),
      });
      setInvitedIds((prev) => [...prev, userId]);
      onInvited && onInvited(userId);
    } catch (err) {
      setError(err.message || "Could not send invite.");
    }
  }

  return (
    <div className={styles.modalOverlay} role="dialog" aria-modal="true">
      <div className={styles.modal}>
        <div className={styles.modalHeader}>
          <h3>Invite people</h3>
          <button onClick={onClose} className={styles.closeButton} aria-label="Close">
            ×
          </button>
        </div>

        <form onSubmit={handleSearch} className={styles.searchRow}>
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search by name or username"
            className={styles.input}
          />
          <button type="submit" disabled={searching} className={styles.buttonSecondary}>
            {searching ? "Searching…" : "Search"}
          </button>
        </form>

        {error && <p className={styles.errorText}>{error}</p>}

        <ul className={styles.userList}>
          {results.map((user) => (
            <li key={user.id} className={styles.userRow}>
              <span>{user.firstName} {user.lastName}</span>
              {invitedIds.includes(user.id) ? (
                <span className={styles.badgePending}>Invited</span>
              ) : (
                <button onClick={() => handleInvite(user.id)} className={styles.buttonPrimary}>
                  Invite
                </button>
              )}
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}