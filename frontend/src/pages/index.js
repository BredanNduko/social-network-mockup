import { useState, useEffect, useCallback } from 'react';
import { useRouter } from 'next/router';
import { api } from '../lib/api';
import { useAuth } from '../context/AuthContext';
import CreatePostForm from '../components/posts/CreatePostForm';
import PostCard from '../components/posts/PostCard';

export default function FeedPage() {
  const router = useRouter();
  const { user, loading: authLoading, isAuthenticated } = useAuth();
  const [posts, setPosts] = useState([]);
  const [loading, setLoading] = useState(true);

  const fetchFeed = useCallback(async () => {
    setLoading(true);
    try {
      const res = await api.get('/api/feed');
      setPosts(res.posts || res.data || res || []);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!authLoading && !isAuthenticated) {
      router.push('/login');
    }
  }, [authLoading, isAuthenticated, router]);

  useEffect(() => {
    if (isAuthenticated) fetchFeed();
  }, [isAuthenticated, fetchFeed]);

  if (authLoading || !isAuthenticated) return null;

  return (
    <div className="feed-page">
      <CreatePostForm
        followers={user.following || []}
        onPostCreated={(newPost) => setPosts((prev) => [newPost, ...prev])}
      />
      {loading ? (
        <p>Loading feed...</p>
      ) : posts.length === 0 ? (
        <p>No posts yet. Be the first to post!</p>
      ) : (
        posts.map((post) => <PostCard key={post.id} post={post} />)
      )}
    </div>
  );
}