import { useState } from 'react';
import { useAuth } from '../../context/AuthContext';
import { api, mediaUrl } from '../../lib/api';

export default function ProfileHeader({ profile, onProfileUpdate }) {
  const { user } = useAuth();
  const [showConfirm, setShowConfirm] = useState(false);
  const [updating, setUpdating] = useState(false);

  const isOwnProfile = user && user.id === profile.id;

  const handleToggleVisibility = async () => {
    setUpdating(true);
    try {
      const res = await api.patch('/api/profile/visibility', {
        is_public: !profile.is_public,
      });
      onProfileUpdate(res.data);
    } finally {
      setUpdating(false);
      setShowConfirm(false);
    }
  };

  return (
    <div>
      {profile.avatar_path && <img src={mediaUrl(profile.avatar_path)} alt={`${profile.first_name}'s avatar`} width={96} height={96} />}
      <h1>
        {profile.first_name} {profile.last_name}
      </h1>
      {profile.nickname && <p>@{profile.nickname}</p>}
      <p>{profile.email}</p>
      <p>Born {profile.date_of_birth}</p>
      {profile.about_me && <p>{profile.about_me}</p>}
      <p>{profile.is_public ? 'Public profile' : 'Private profile'}</p>

      {isOwnProfile && (
        <div>
          <button onClick={() => setShowConfirm(true)} disabled={updating}>
            Switch to {profile.is_public ? 'private' : 'public'}
          </button>
          {showConfirm && (
            <div role="dialog">
              <p>
                Are you sure you want to make your profile {profile.is_public ? 'private' : 'public'}?
              </p>
              <button onClick={handleToggleVisibility} disabled={updating}>
                {updating ? 'Updating...' : 'Confirm'}
              </button>
              <button onClick={() => setShowConfirm(false)} disabled={updating}>
                Cancel
              </button>
            </div>
          )}
        </div>
      )}
    </div>
  );
}