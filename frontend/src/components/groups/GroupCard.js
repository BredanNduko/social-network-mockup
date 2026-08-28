import Link from "next/link";
import styles from "../../styles/Groups.module.css";
import { mediaUrl } from "../../lib/api";

export default function GroupCard({ group, onRequestJoin, onLeave }) {
  const {
    id,
    title,
    description,
    image_path: imagePath,
    privacy,
    member_count: memberCount,
    is_member: isMember,
    is_pending: isPending,
  } = group;
  return (
    <div className={styles.card}>
      {imagePath && (
        <img className={styles.groupImage} src={mediaUrl(imagePath)} alt="" />
      )}
      <div className={styles.cardHeader}>
        <h3>
          <Link href={`/groups/${id}`}>{title}</Link>
        </h3>
        <span className={styles.memberCount}>{memberCount || 0} members</span>
      </div>
      <p className={styles.cardDescription}>{description}</p>
      <div className={styles.cardFooter}>
        <span className={styles.badgePending}>
          {privacy === "private" ? "Private" : "Public"}
        </span>
        {isMember ? (
          <>
            <span className={styles.badgeMember}>Joined</span>
            <button
              onClick={() => onLeave(id)}
              className={styles.buttonSecondary}
            >
              Leave
            </button>
          </>
        ) : isPending ? (
          <span className={styles.badgePending}>Request sent</span>
        ) : (
          <button
            onClick={() => onRequestJoin(id)}
            className={styles.buttonSecondary}
          >
            {privacy === "public" ? "Join" : "Request to join"}
          </button>
        )}
      </div>
    </div>
  );
}
