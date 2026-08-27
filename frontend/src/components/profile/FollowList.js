import { useState } from 'react';
import Link from 'next/link';
import { useAuth } from '../../context/AuthContext';
import { api } from '../../lib/api';

export default function FollowList({ profile, followers, following, onFollowChange }) {
  const { user } = useAuth();
  const [showUnfollowConfirm, setShowUnfollowConfirm] = useState(false);
  const [busy, setBusy] = useState(false);

  const isOwnProfile = user && user.id === profile.id;
  const isFollowing = followers.some((f) => String(f.id) === String(user?.id));
  const pendingRequest = followers.find((f) => f.id === user?.id && f.status === 'pending');

  const handleFollow = async () => {
    setBusy(true);
    try {
      await api.post(`/api/follow/${profile.id}`);
      onFollowChange();
    } finally {
      setBusy(false);
    }
  };

  const handleUnfollow = async () => {
    setBusy(true);
    try {
      await api.delete(`/api/follow/${profile.id}`);
      onFollowChange();
    } finally {
      setBusy(false);
      setShowUnfollowConfirm(false);
    }
  };

  const handleRespondToRequest = async (followerId, accept) => {
    setBusy(true);
    try {
      await api.post(`/api/follow/${followerId}/${accept ? 'accept' : 'decline'}`);
      onFollowChange();
    } finally {
      setBusy(false);
    }
  };

  return (
    <div>
      {!isOwnProfile && (
        <div>
          {isFollowing ? (
            <>
              <button onClick={() => setShowUnfollowConfirm(true)} disabled={busy}>
                Unfollow
              </button>
              {showUnfollowConfirm && (
                <div role="dialog">
                  <p>Unfollow {profile.first_name}?</p>
                  <button onClick={handleUnfollow} disabled={busy}>
                    {busy ? 'Unfollowing...' : 'Confirm'}
                  </button>
                  <button onClick={() => setShowUnfollowConfirm(false)} disabled={busy}>
                    Cancel
                  </button>
                </div>
              )}
            </>
          ) : pendingRequest ? (
            <button disabled>Request sent</button>
          ) : (
            <button onClick={handleFollow} disabled={busy}>
              Follow
            </button>
          )}
        </div>
      )}

      <section>
        <h2>Followers ({followers.length})</h2>
        <ul>
          {followers.map((f) => (
            <li key={f.id}>
              <Link href={`/profile/${f.id}`}>
                {f.first_name} {f.last_name}
              </Link>
              {isOwnProfile && f.status === 'pending' && (
                <>
                  <button onClick={() => handleRespondToRequest(f.id, true)} disabled={busy}>
                    Accept
                  </button>
                  <button onClick={() => handleRespondToRequest(f.id, false)} disabled={busy}>
                    Decline
                  </button>
                </>
              )}
            </li>
          ))}
        </ul>
      </section>

      <section>
        <h2>Following ({following.length})</h2>
        <ul>
          {following.map((f) => (
            <li key={f.id}>
              <Link href={`/profile/${f.id}`}>
                {f.first_name} {f.last_name}
              </Link>
            </li>
          ))}
        </ul>
      </section>
    </div>
  );
}