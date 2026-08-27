import { useCallback, useEffect, useState } from 'react';
import { useRouter } from 'next/router';
import { api, ApiError } from '../../lib/api';
import { useAuth } from '../../context/AuthContext';
import ProfileHeader from '../../components/profile/ProfileHeader';
import FollowList from '../../components/profile/FollowList';
import PostCard from '../../components/posts/PostCard';

export default function ProfilePage() {
  const router = useRouter();
  const { id } = router.query;
  const { user, loading: authLoading } = useAuth();
  const [profile, setProfile] = useState(null);
  const [privateProfile, setPrivateProfile] = useState(false);
  const [followRequested, setFollowRequested] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [followError, setFollowError] = useState(null);

  const fetchProfile = useCallback(async () => {
    if (!id) return;
    setLoading(true);
    setError(null);
    setPrivateProfile(false);
    setFollowRequested(false);
    try {
      const response = await api.get(`/api/profile/${id}`);
      setProfile(response.data || response);
    } catch (err) {
      if (err instanceof ApiError && err.status === 403) {
        setProfile({ id: String(id), first_name: 'Private', last_name: 'Profile', is_public: false });
        setPrivateProfile(true);
      } else {
        setError(err.message || 'Profile not found.');
      }
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => { fetchProfile(); }, [fetchProfile]);

  if (authLoading || loading) return <main><p>Loading profile...</p></main>;
  if (error) return <main><p className="error-message">{error}</p></main>;
  if (!profile) return null;

  if (privateProfile) {
    return (
      <main className="content-column">
        <section className="profile-card private-profile-card">
          <p className="eyebrow">Private profile</p>
          <h1>This profile is private</h1>
          <p className="muted">Follow this user to see their profile information and activity.</p>
          {String(user?.id) !== String(profile.id) && (
            <>
              <button className="button-primary" disabled={followRequested} onClick={async () => {
                setFollowError(null);
                try {
                  await api.post(`/api/follow/${profile.id}`);
                  setFollowRequested(true);
                } catch (err) {
                  setFollowError(err.message || 'Could not send follow request.');
                }
              }}>{followRequested ? 'Request sent' : 'Request to follow'}</button>
              {followError && <p className="error-message">{followError}</p>}
            </>
          )}
        </section>
      </main>
    );
  }

  return (
    <main className="content-column">
      <ProfileHeader profile={profile} onProfileUpdate={setProfile} />
      <FollowList
        profile={profile}
        followers={profile.followers || []}
        following={profile.following || []}
        pendingFollowers={profile.pending_followers || []}
        onFollowChange={fetchProfile}
      />
      <section className="section-card">
        <h2>Posts</h2>
        {(profile.posts || []).length === 0 ? <p className="muted">No visible posts yet.</p> : profile.posts.map((post) => <PostCard key={post.id} post={post} />)}
      </section>
    </main>
  );
}
