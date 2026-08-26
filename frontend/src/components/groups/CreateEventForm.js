import { useState } from 'react';
import { api } from '../../lib/api';
import styles from '../../styles/Groups.module.css';

export default function CreateEventForm({ groupId, onCreated, onCancel }) {
	const [title, setTitle] = useState('');
	const [description, setDescription] = useState('');
	const [eventTime, setEventTime] = useState('');
	const [submitting, setSubmitting] = useState(false);
	const [error, setError] = useState(null);

	async function handleSubmit(event) {
		event.preventDefault();
		if (!title.trim() || !eventTime) {
			setError('Title and date/time are required.');
			return;
		}
		setSubmitting(true);
		setError(null);
		try {
			const created = await api.post(`/api/groups/${groupId}/events`, {
				title, description, event_time: new Date(eventTime).toISOString(),
			});
			onCreated(created);
			setTitle(''); setDescription(''); setEventTime('');
		} catch (err) {
			setError(err.message || 'Could not create the event.');
		} finally {
			setSubmitting(false);
		}
	}

	return (
		<form onSubmit={handleSubmit} className={styles.form}>
			<label className={styles.label}>Event title<input type="text" value={title} onChange={(event) => setTitle(event.target.value)} className={styles.input} /></label>
			<label className={styles.label}>Description<textarea value={description} onChange={(event) => setDescription(event.target.value)} className={styles.textarea} /></label>
			<label className={styles.label}>Date and time<input type="datetime-local" value={eventTime} onChange={(event) => setEventTime(event.target.value)} className={styles.input} /></label>
			{error && <p className={styles.errorText}>{error}</p>}
			<div className={styles.formActions}>
				<button type="submit" disabled={submitting} className={styles.buttonPrimary}>{submitting ? 'Creating...' : 'Create event'}</button>
				{onCancel && <button type="button" onClick={onCancel} className={styles.buttonSecondary}>Cancel</button>}
			</div>
		</form>
	);
}
