import { useState } from 'react';
import { api } from '../../lib/api';
import styles from '../../styles/Groups.module.css';

export default function CreateGroupForm({ onCreated, onCancel }) {
	const [title, setTitle] = useState('');
	const [description, setDescription] = useState('');
	const [submitting, setSubmitting] = useState(false);
	const [error, setError] = useState(null);

	async function handleSubmit(event) {
		event.preventDefault();
		if (!title.trim() || !description.trim()) {
			setError('Title and description are both required.');
			return;
		}
		setSubmitting(true);
		setError(null);
		try {
			const newGroup = await api.post('/api/groups', { title, description });
			onCreated(newGroup);
			setTitle('');
			setDescription('');
		} catch (err) {
			setError(err.message || 'Could not create the group. Try again.');
		} finally {
			setSubmitting(false);
		}
	}

	return (
		<form onSubmit={handleSubmit} className={styles.form}>
			<label className={styles.label}>Group title<input type="text" value={title} onChange={(event) => setTitle(event.target.value)} className={styles.input} /></label>
			<label className={styles.label}>Description<textarea value={description} onChange={(event) => setDescription(event.target.value)} className={styles.textarea} /></label>
			{error && <p className={styles.errorText}>{error}</p>}
			<div className={styles.formActions}>
				<button type="submit" disabled={submitting} className={styles.buttonPrimary}>{submitting ? 'Creating...' : 'Create group'}</button>
				{onCancel && <button type="button" onClick={onCancel} className={styles.buttonSecondary}>Cancel</button>}
			</div>
		</form>
	);
}
