import { useState } from "react";
import Link from "next/link";
import { useAuth } from "../../context/AuthContext";
import { api } from "../../lib/api";

export default function FollowList({
  profile,
  followers = [],
  following = [],
  pendingFollowers = [],
  onFollowChange,
}) {
  const { user } = useAuth();
  const [confirmUnfollow, setConfirmUnfollow] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(null);

  const isOwnProfile = user && String(user.id) === String(profile.id);
  const isFollowing = followers.some(
    (item) => String(item.id) === String(user?.id),
  );

  async function follow() {
    setBusy(true);
    setError(null);
    try {
      await api.post(`/api/follow/${profile.id}`);
      onFollowChange?.();
    } catch (err) {
      setError(err.message || "Could not follow this user.");
    } finally {
      setBusy(false);
    }
  }

  async function unfollow() {
    setBusy(true);
    setError(null);
    try {
      await api.delete(`/api/follow/${profile.id}`);
      onFollowChange?.();
    } catch (err) {
      setError(err.message || "Could not unfollow this user.");
    } finally {
      setBusy(false);
      setConfirmUnfollow(false);
    }
  }

  async function decideRequest(followerId, action) {
    setBusy(true);
    setError(null);
    try {
      await api.post(`/api/follow/${followerId}/${action}`);
      onFollowChange?.();
    } catch (err) {
      setError(err.message || "Could not update the follow request.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="follow-section">
      {!isOwnProfile && (
        <div className="follow-action">
          {error && (
            <p className="error-message" role="alert">
              {error}
            </p>
          )}
          {isFollowing ? (
            <>
              <button
                className="button-secondary"
                onClick={() => setConfirmUnfollow(true)}
                disabled={busy}
              >
                Unfollow
              </button>
              {confirmUnfollow && (
                <div className="confirm-panel" role="dialog" aria-modal="true">
                  <p>
                    Stop following {profile.first_name} {profile.last_name}?
                  </p>
                  <div className="button-row">
                    <button
                      className="button-danger"
                      onClick={unfollow}
                      disabled={busy}
                    >
                      Confirm unfollow
                    </button>
                    <button
                      className="button-secondary"
                      onClick={() => setConfirmUnfollow(false)}
                      disabled={busy}
                    >
                      Cancel
                    </button>
                  </div>
                </div>
              )}
            </>
          ) : (
            <button className="button-primary" onClick={follow} disabled={busy}>
              {busy
                ? "Sending..."
                : profile.is_public
                  ? "Follow"
                  : "Request to follow"}
            </button>
          )}
        </div>
      )}

      {isOwnProfile && pendingFollowers.length > 0 && (
        <div className="list-card">
          <h2>Follow requests ({pendingFollowers.length})</h2>
          <ul className="clean-list">
            {pendingFollowers.map((item) => (
              <li key={item.id} className="list-row">
                <Link href={`/profile/${item.id}`}>
                  {item.first_name} {item.last_name}
                </Link>
                <div className="button-row">
                  <button
                    className="button-primary"
                    onClick={() => decideRequest(item.id, "accept")}
                    disabled={busy}
                  >
                    Accept
                  </button>
                  <button
                    className="button-secondary"
                    onClick={() => decideRequest(item.id, "decline")}
                    disabled={busy}
                  >
                    Decline
                  </button>
                </div>
              </li>
            ))}
          </ul>
        </div>
      )}

      <div className="follow-columns">
        <div className="list-card">
          <h2>Followers ({followers.length})</h2>
          {followers.length === 0 ? (
            <p className="muted">No followers yet.</p>
          ) : (
            <ul className="clean-list">
              {followers.map((item) => (
                <li key={item.id}>
                  <Link href={`/profile/${item.id}`}>
                    {item.first_name} {item.last_name}
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </div>
        <div className="list-card">
          <h2>Following ({following.length})</h2>
          {following.length === 0 ? (
            <p className="muted">Not following anyone yet.</p>
          ) : (
            <ul className="clean-list">
              {following.map((item) => (
                <li key={item.id}>
                  <Link href={`/profile/${item.id}`}>
                    {item.first_name} {item.last_name}
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </section>
  );
}
