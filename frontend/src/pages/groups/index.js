import { useEffect, useState } from "react";
import GroupCard from "../../components/groups/GroupCard";
import CreateGroupForm from "../../components/groups/CreateGroupForm";
import { api } from "../../lib/api";
import styles from "../../styles/Groups.module.css";

export default function GroupsIndexPage() {
  const [groups, setGroups] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [invitations, setInvitations] = useState([]);
  const [showCreateForm, setShowCreateForm] = useState(false);
  const [query, setQuery] = useState("");

  useEffect(() => {
    loadGroups();
  }, []);

  async function loadGroups() {
    setLoading(true);
    setError(null);
    try {
      const [data, invitationData] = await Promise.all([
        api.get("/api/groups"),
        api.get("/api/groups/invitations"),
      ]);
      setGroups(data.groups || []);
      setInvitations(invitationData.invitations || []);
    } catch (err) {
      setError(err.message || "Could not load groups.");
    } finally {
      setLoading(false);
    }
  }

  async function decideInvitation(invitationId, action) {
    try {
      await api.patch(`/api/groups/invitations/${invitationId}`, { action });
      setInvitations((previous) =>
        previous.filter((item) => item.id !== invitationId),
      );
      if (action === "accept") await loadGroups();
    } catch (err) {
      setError(err.message || "Could not update the group invitation.");
    }
  }

  async function handleRequestJoin(groupId) {
    try {
      await api.post(`/api/groups/${groupId}/join`);
      setGroups((previous) =>
        previous.map((group) =>
          group.id === groupId
            ? { ...group, is_pending: true, is_member: false }
            : group,
        ),
      );
      await loadGroups();
    } catch (err) {
      window.alert(err.message || "Could not send join request.");
    }
  }

  async function handleLeave(groupId) {
    try {
      await api.delete(`/api/groups/${groupId}/membership`);
      await loadGroups();
    } catch (err) {
      setError(err.message || "Could not leave the group.");
    }
  }

  function handleGroupCreated(newGroup) {
    setGroups((previous) => [
      {
        ...newGroup,
        member_count: 1,
        is_member: true,
        is_pending: false,
      },
      ...previous,
    ]);
    setShowCreateForm(false);
  }

  return (
    <div className={styles.page}>
      <div className={styles.pageHeader}>
        <h1>Groups</h1>
        <button
          onClick={() => setShowCreateForm((value) => !value)}
          className={styles.buttonPrimary}
        >
          {showCreateForm ? "Close" : "Create group"}
        </button>
      </div>

      {showCreateForm && (
        <CreateGroupForm
          onCreated={handleGroupCreated}
          onCancel={() => setShowCreateForm(false)}
        />
      )}

      {loading && <p>Loading groups...</p>}
      {error && <p className={styles.errorText}>{error}</p>}
      <form
        className={styles.searchRow}
        onSubmit={(event) => event.preventDefault()}
      >
        <input
          className={styles.input}
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="Search groups by name"
        />
      </form>

      {invitations.length > 0 && (
        <section className={styles.section}>
          <h2>Pending group actions</h2>
          <ul className={styles.userList}>
            {invitations.map((invitation) => {
              const isRequest = invitation.type === "join_request";
              return (
                <li key={invitation.id} className={styles.userRow}>
                  <span>
                    {isRequest
                      ? `${invitation.actor_name || "Someone"} is requesting to join ${invitation.group_title || "this group"}`
                      : `${invitation.actor_name || "Someone"} invited you to ${invitation.group_title || "a group"}`}
                  </span>
                  <span className={styles.formActions}>
                    <button
                      onClick={() => decideInvitation(invitation.id, "accept")}
                      className={styles.buttonPrimary}
                    >
                      {isRequest ? "Approve" : "Accept"}
                    </button>
                    <button
                      onClick={() => decideInvitation(invitation.id, "decline")}
                      className={styles.buttonSecondary}
                    >
                      {isRequest ? "Refuse" : "Decline"}
                    </button>
                  </span>
                </li>
              );
            })}
          </ul>
        </section>
      )}

      <div className={styles.grid}>
        {!loading && groups.length === 0 && (
          <p>No groups yet. Create the first one.</p>
        )}
        {groups
          .filter((group) =>
            group.title.toLowerCase().includes(query.toLowerCase()),
          )
          .map((group) => (
            <GroupCard
              key={group.id}
              group={group}
              onRequestJoin={handleRequestJoin}
              onLeave={handleLeave}
            />
          ))}
        {!loading &&
          groups.length > 0 &&
          groups.filter((group) =>
            group.title.toLowerCase().includes(query.toLowerCase()),
          ).length === 0 && <p>No groups found.</p>}
      </div>
    </div>
  );
}
