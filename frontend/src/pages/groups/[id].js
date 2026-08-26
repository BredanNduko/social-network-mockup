import { useEffect, useState } from 'react';
import { useRouter } from 'next/router';
import GroupInviteModal from '../../components/groups/GroupInviteModal';
import EventCard from '../../components/groups/EventCard';
import CreateEventForm from '../../components/groups/CreateEventForm';
import { api } from '../../lib/api';
import styles from '../../styles/Groups.module.css';

export default function GroupDetailPage() {
	const router = useRouter();
	const { id } = router.query;
	const [group, setGroup] = useState(null);
	const [loading, setLoading] = useState(true);
	const [error, setError] = useState(null);
	const [showInvite, setShowInvite] = useState(false);
	const [showEventForm, setShowEventForm] = useState(false);

	useEffect(() => {
		if (!id) return;
		loadGroup();
	}, [id]);

	async function loadGroup() {
		setLoading(true);
		setError(null);
		try {
			const data = await api.get(`/api/groups/${id}`);
			const [memberData, eventData] = await Promise.all([
				api.get(`/api/groups/${id}/members`),
				api.get(`/api/groups/${id}/events`),
			]);
			setGroup({
				...data.group,
				memberCount: data.member_count,
				isMember: data.is_member,
				members: memberData.members || [],
				events: eventData.events || [],
			});
		} catch (err) {
			setError(err.message || 'Could not load this group.');
		} finally {
			setLoading(false);
		}
	}

	function handleEventCreated(event) {
		setGroup((previous) => ({ ...previous, events: [event, ...(previous.events || [])] }));
		setShowEventForm(false);
	}

	if (loading) return <div className={styles.page}><p>Loading group...</p></div>;
	if (error) return <div className={styles.page}><p className={styles.errorText}>{error}</p></div>;
	if (!group) return null;

	return (
		<div className={styles.page}>
			<div className={styles.pageHeader}>
				<div>
					<h1>{group.title}</h1>
					<p className={styles.cardDescription}>{group.description}</p>
				</div>
				{group.isMember && (
					<button onClick={() => setShowInvite(true)} className={styles.buttonPrimary}>
						Invite people
					</button>
				)}
			</div>

			{showInvite && <GroupInviteModal groupId={id} onClose={() => setShowInvite(false)} />}

			<section className={styles.section}>
				<h2>Members ({group.memberCount || 0})</h2>
				<ul className={styles.userList}>
					{group.members.map((member) => (
						<li key={member.user_id} className={styles.userRow}>{member.user_id}</li>
					))}
				</ul>
			</section>

			<section className={styles.section}>
				<div className={styles.pageHeader}>
					<h2>Events</h2>
					{group.isMember && (
						<button onClick={() => setShowEventForm((value) => !value)} className={styles.buttonSecondary}>
							{showEventForm ? 'Close' : 'Create event'}
						</button>
					)}
				</div>
				{showEventForm && (
					<CreateEventForm groupId={id} onCreated={handleEventCreated} onCancel={() => setShowEventForm(false)} />
				)}
				<div className={styles.grid}>
					{(group.events || []).length === 0 && <p>No events yet.</p>}
					{(group.events || []).map((event) => <EventCard key={event.id} event={event} />)}
				</div>
			</section>
		</div>
	);
}
