import Link from "next/link";
import styles from "../styles/Groups.module.css";

// Displays one group's summary. Used on the browse/groups list page.
// Expected `group` shape (adjust to match your backend's JSON):
// { id, title, description, memberCount, isMember, isPending }
export default function GroupCard({ group, onRequestJoin }) {
  const { id, title, description, memberCount, isMember, isPending } = group;

  return (
    <div className={styles.card}>
      <div className={styles.cardHeader}>
        <h3>
          <Link href={`/groups/${id}`}>{title}</Link>
        </h3>
        <span className={styles.memberCount}>{memberCount} members</span>
      </div>

      <p className={styles.cardDescription}>{description}</p>

      <div className={styles.cardFooter}>
        {isMember ? (
          <span className={styles.badgeMember}>You're a member</span>
        ) : isPending ? (
          <span className={styles.badgePending}>Request pending</span>
        ) : (
          <button onClick={() => onRequestJoin(id)} className={styles.buttonSecondary}>
            Request to join
          </button>
        )}
      </div>
    </div>
  );
}