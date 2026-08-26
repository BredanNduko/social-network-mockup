import Link from 'next/link';
import styles from '../../styles/Groups.module.css';

export default function GroupCard({ group, onRequestJoin }) {
	const { id, title, description, member_count: memberCount, is_member: isMember, is_pending: isPending } = group;
	return (
		<div className={styles.card}>
			<div className={styles.cardHeader}>
				<h3><Link href={`/groups/${id}`}>{title}</Link></h3>
				<span className={styles.memberCount}>{memberCount || 0} members</span>
			</div>
			<p className={styles.cardDescription}>{description}</p>
			<div className={styles.cardFooter}>
				{isMember ? <span className={styles.badgeMember}>You're a member</span> : isPending ? <span className={styles.badgePending}>Request pending</span> : <button onClick={() => onRequestJoin(id)} className={styles.buttonSecondary}>Request to join</button>}
			</div>
		</div>
	);
}
