import { useEffect, useState } from "react";
import GroupCard from "../../components/GroupCard";
import CreateGroupForm from "../../components/CreateGroupForm";
import styles from "../../styles/Groups.module.css";

// Spec: "a section where you can browse through all groups" +
// creating a group. Assumes GET /api/groups and
// POST /api/groups/:id/join for join requests.
export default function GroupsIndexPage() {
  const [groups, setGroups] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [showCreateForm, setShowCreateForm] = useState(false);

  useEffect(() => {
    loadGroups();
  }, []);

  async function loadGroups() {
    setLoading(true);
    setError(null);
    try {
      const { apiFetch } = await import("../../lib/api");
      const data = await apiFetch("/api/groups");
      setGroups(data);
    } catch (err) {
      setError(err.message || "Could not load groups.");
    } finally {
      setLoading(false);
    }
  }

  async function handleRequestJoin(groupId) {
    try {
      const { apiFetch } = await import("../../lib/api");
      await apiFetch(`/api/groups/${groupId}/join`, { method: "POST" });
      setGroups((prev) =>
        prev.map((g) => (g.id === groupId ? { ...g, isPending: true } : g))
      );
    } catch (err) {
      alert(err.message || "Could not send join request.");
    }
  }

  function handleGroupCreated(newGroup) {
    setGroups((prev) => [newGroup, ...prev]);
    setShowCreateForm(false);
  }

  return (
    <div className={styles.page}>
      <div className={styles.pageHeader}>
        <h1>Groups</h1>
        <button onClick={() => setShowCreateForm((v) => !v)} className={styles.buttonPrimary}>
          {showCreateForm ? "Close" : "Create group"}
        </button>
      </div>

      {showCreateForm && (
        <CreateGroupForm
          onCreated={handleGroupCreated}
          onCancel={() => setShowCreateForm(false)}
        />
      )}

      {loading && <p>Loading groups…</p>}
      {error && <p className={styles.errorText}>{error}</p>}

      <div className={styles.grid}>
        {!loading && groups.length === 0 && <p>No groups yet. Create the first one.</p>}
        {groups.map((group) => (
          <GroupCard key={group.id} group={group} onRequestJoin={handleRequestJoin} />
        ))}
      </div>
    </div>
  );
}gi