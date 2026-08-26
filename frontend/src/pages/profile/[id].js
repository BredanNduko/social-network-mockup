import { useState, useEffect, useCallback } from 'react';
import { useRouter } from 'next/router';
import { api } from '../../lib/api';
import { useAuth } from '../../context/AuthContext';
import ProfileHeader from '../../components/profile/ProfileHeader';
import FollowList from '../../components/profile/FollowList';
import PostCard from '../../components/posts/PostCard';

export default function ProfilePage() {
  const router = useRouter();
  const { id } = router.query;
  const { loading: authLoading } = useAuth();

  const [profile, setProfile] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  const fetchProfile = useCallback(async () => {
    if (!id) return;
    setLoading(true);
    try {
      const res = await api.get(`/api/profile/${id}`);
      setProfile(res.data || res);
      setError(null);
    } catch (err) {
      setError(err.code === 'forbidden' ? 'This profile is private.' : 'Profile not found.');
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    fetchProfile();
  }, [fetchProfile]);

  if (authLoading || loading) return <p>Loading...</p>;
  if (error) return <p>{error}</p>;
  if (!profile) return null;

  return (
    <div>
      <ProfileHeader profile={profile} onProfileUpdate={setProfile} />
      <FollowList
        profile={profile}
        followers={profile.followers || []}
        following={profile.following || []}
        onFollowChange={fetchProfile}
      />
      <section>
        <h2>Posts</h2>
        {(profile.posts || []).length === 0 ? <p>No posts yet.</p> : profile.posts.map((post) => <PostCard key={post.id} post={post} />)}
      </section>
    </div>
  );
}