import { useState } from "react";
import { api } from "../../lib/api";
import styles from "../../styles/Groups.module.css";

export default function GroupInviteModal({ groupId, onClose, onInvited }) {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState([]);
  const [invitedIds, setInvitedIds] = useState([]);
  const [error, setError] = useState(null);

  async function handleSearch(event) {
    event.preventDefault();
    if (!query.trim()) return;
    try {
      const data = await api.get(
        `/api/profile/search?q=${encodeURIComponent(query)}`,
      );
      setResults(data.users || data.data || data);
      setError(null);
    } catch (err) {
      setError(err.message || "Search failed.");
    }
  }

  async function handleInvite(userId) {
    try {
      const normalizedUserId = String(userId);
      await api.post(`/api/groups/${groupId}/invite`, {
        user_id: normalizedUserId,
      });
      setInvitedIds((previous) => [...previous, normalizedUserId]);
      if (onInvited) onInvited(normalizedUserId);
    } catch (err) {
      setError(err.message || "Could not send invite.");
    }
  }

  return (
    <div className={styles.modalOverlay} role="dialog" aria-modal="true">
      <div className={styles.modal}>
        <div className={styles.modalHeader}>
          <h3>Invite people</h3>
          <button
            onClick={onClose}
            className={styles.closeButton}
            aria-label="Close"
          >
            x
          </button>
        </div>
        <form onSubmit={handleSearch} className={styles.searchRow}>
          <input
            type="text"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Search by name or username"
            className={styles.input}
          />
          <button type="submit" className={styles.buttonSecondary}>
            Search
          </button>
        </form>
        {error && <p className={styles.errorText}>{error}</p>}
        <ul className={styles.userList}>
          {results.map((user) => {
            const userId = String(user.id);
            return (
              <li key={userId} className={styles.userRow}>
                <span>
                  {user.first_name || user.firstName}{" "}
                  {user.last_name || user.lastName}
                </span>
                {invitedIds.includes(userId) ? (
                  <span className={styles.badgePending}>Invited</span>
                ) : (
                  <button
                    onClick={() => handleInvite(userId)}
                    className={styles.buttonPrimary}
                  >
                    Invite
                  </button>
                )}
              </li>
            );
          })}
        </ul>
      </div>
    </div>
  );
}
