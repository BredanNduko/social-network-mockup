import { useState } from "react";
import Link from "next/link";
import { useAuth } from "../../context/AuthContext";
import { api, mediaUrl } from "../../lib/api";

export default function ProfileHeader({ profile, onProfileUpdate }) {
  const { user } = useAuth();
  const [confirming, setConfirming] = useState(false);
  const [updating, setUpdating] = useState(false);
  const [error, setError] = useState(null);

  const isOwnProfile = user && String(user.id) === String(profile.id);

  async function toggleVisibility() {
    setUpdating(true);
    setError(null);
    try {
      const response = await api.patch("/api/profile/visibility", {
        is_public: !profile.is_public,
      });
      // The server answers with only the changed field, so keep the rest of the profile.
      onProfileUpdate((current) => ({ ...current, ...(response.data || response) }));
      setConfirming(false);
    } catch (err) {
      setError(err.message || "Could not update profile visibility.");
    } finally {
      setUpdating(false);
    }
  }

  return (
    <section className="profile-card">
      <div className="profile-summary">
        {profile.avatar_path ? (
          <img
            className="avatar avatar-large"
            src={mediaUrl(profile.avatar_path)}
            alt="Profile avatar"
          />
        ) : (
          <div
            className="avatar avatar-large avatar-placeholder"
            aria-hidden="true"
          >
            {(profile.first_name || "?").charAt(0)}
          </div>
        )}
        <div>
          <p className="eyebrow">Profile</p>
          <h1>
            {profile.first_name} {profile.last_name}
          </h1>
          {profile.nickname && <p className="muted">@{profile.nickname}</p>}
          <span className="status-pill">
            {profile.is_public ? "Public profile" : "Private profile"}
          </span>
        </div>
      </div>

      <div className="profile-details">
        {profile.email && (
          <p>
            <strong>Email:</strong> {profile.email}
          </p>
        )}
        {profile.date_of_birth && (
          <p>
            <strong>Date of birth:</strong>{" "}
            {new Date(profile.date_of_birth).toLocaleDateString()}
          </p>
        )}
        {profile.about_me && <p>{profile.about_me}</p>}
      </div>

      {isOwnProfile && (
        <div>
          {error && (
            <p className="error-message" role="alert">
              {error}
            </p>
          )}
          <button
            className="button-secondary"
            onClick={() => setConfirming(true)}
            disabled={updating}
          >
            Make profile {profile.is_public ? "private" : "public"}
          </button>
          {confirming && (
            <div className="confirm-panel" role="dialog" aria-modal="true">
              <p>
                Change this profile to{" "}
                {profile.is_public ? "private" : "public"}?
              </p>
              <div className="button-row">
                <button
                  className="button-primary"
                  onClick={toggleVisibility}
                  disabled={updating}
                >
                  {updating ? "Saving..." : "Confirm"}
                </button>
                <button
                  className="button-secondary"
                  onClick={() => setConfirming(false)}
                  disabled={updating}
                >
                  Cancel
                </button>
              </div>
            </div>
          )}
        </div>
      )}

      {!isOwnProfile && (
        <Link className="button-secondary" href={`/chat?user=${profile.id}`}>
          Message
        </Link>
      )}
    </section>
  );
}
