import { useEffect, useState } from 'react';
import GroupCard from '../../components/groups/GroupCard';
import CreateGroupForm from '../../components/groups/CreateGroupForm';
import { api } from '../../lib/api';
import styles from '../../styles/Groups.module.css';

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
			const data = await api.get('/api/groups');
			setGroups(data.groups || []);
		} catch (err) {
			setError(err.message || 'Could not load groups.');
		} finally {
			setLoading(false);
		}
	}

	async function handleRequestJoin(groupId) {
		try {
			await api.post(`/api/groups/${groupId}/join`);
			setGroups((previous) => previous.map((group) => (
				group.id === groupId ? { ...group, is_pending: true } : group
			)));
		} catch (err) {
			window.alert(err.message || 'Could not send join request.');
		}
	}

	function handleGroupCreated(newGroup) {
		setGroups((previous) => [newGroup, ...previous]);
		setShowCreateForm(false);
	}

	return (
		<div className={styles.page}>
			<div className={styles.pageHeader}>
				<h1>Groups</h1>
				<button onClick={() => setShowCreateForm((value) => !value)} className={styles.buttonPrimary}>
					{showCreateForm ? 'Close' : 'Create group'}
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

			<div className={styles.grid}>
				{!loading && groups.length === 0 && <p>No groups yet. Create the first one.</p>}
				{groups.map((group) => (
					<GroupCard key={group.id} group={group} onRequestJoin={handleRequestJoin} />
				))}
			</div>
		</div>
	);
}
