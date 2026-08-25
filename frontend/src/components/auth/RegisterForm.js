import { useState } from 'react';
import { useRouter } from 'next/router';
import { useAuth } from '../../context/AuthContext';
import { ApiError } from '../../lib/api';

const initialState = {
  email: '',
  password: '',
  first_name: '',
  last_name: '',
  date_of_birth: '',
  nickname: '',
  about_me: '',
};

export default function RegisterForm() {
  const { register } = useAuth();
  const router = useRouter();
  const [form, setForm] = useState(initialState);
  const [avatar, setAvatar] = useState(null);
  const [error, setError] = useState(null);
  const [submitting, setSubmitting] = useState(false);

  const handleChange = (e) => {
    setForm({ ...form, [e.target.name]: e.target.value });
  };

  const handleAvatarChange = (e) => {
    setAvatar(e.target.files[0] || null);
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError(null);
    setSubmitting(true);

    const formData = new FormData();
    Object.entries(form).forEach(([key, value]) => formData.append(key, value));
    if (avatar) formData.append('avatar', avatar);

    try {
      await register(formData);
      router.push('/');
    } catch (err) {
      if (err instanceof ApiError && err.code === 'already_exists') {
        setError('An account with this email already exists.');
      } else if (err instanceof ApiError && err.code === 'validation_error') {
        setError(err.message);
      } else {
        setError('Something went wrong. Please try again.');
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <form onSubmit={handleSubmit}>
      <div>
        <label htmlFor="email" className="form-label">Email</label>
        <input id="email" name="email" type="email" className="form-input" value={form.email} onChange={handleChange} required />
      </div>
      <div>
        <label htmlFor="password" className="form-label">Password</label>
        <input id="password" name="password" className="form-input" type="password" value={form.password} onChange={handleChange} required />
      </div>
      <div>
        <label htmlFor="first_name" className="form-label">First Name</label>
        <input id="first_name" name="first_name" className='form-input' value={form.first_name} onChange={handleChange} required />
      </div>
      <div>
        <label htmlFor="last_name" className="form-label">Last Name</label>
        <input id="last_name" name="last_name" className="form-input" value={form.last_name} onChange={handleChange} required />
      </div>
      <div>
        <label htmlFor="date_of_birth" className="form-label">Date of Birth</label>
        <input
          id="date_of_birth"
          name="date_of_birth"
          type="date"
          className="form-input"
          value={form.date_of_birth}
          onChange={handleChange}
          required
        />
      </div>
      <div>
        <label htmlFor="avatar"className="form-label">Avatar (optional)</label>
        <input id="avatar" name="avatar" className="form-input" type="file" accept="image/jpeg,image/png,image/gif" onChange={handleAvatarChange} />
      </div>
      <div>
        <label htmlFor="nickname" className="form-label">Nickname (optional)</label>
        <input id="nickname" className="form-input" name="nickname" value={form.nickname} onChange={handleChange} />
      </div>
      <div>
        <label htmlFor="about_me" className="form-label">About Me (optional)</label>
        <textarea id="about_me" className="form-input" rows={4} name="about_me" value={form.about_me} onChange={handleChange} />
      </div>
      {error && <p role="alert">{error}</p>}
      <button className="form-button" type="submit" disabled={submitting}>
        {submitting ? 'Creating account...' : 'Register'}
      </button>
    </form>
  );
}