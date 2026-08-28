import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/router";
import { api } from "../lib/api";
import { useAuth } from "../context/AuthContext";
import CreatePostForm from "../components/posts/CreatePostForm";
import PostCard from "../components/posts/PostCard";

export default function FeedPage() {
  const router = useRouter();
  const { user, loading: authLoading, isAuthenticated } = useAuth();
  const [posts, setPosts] = useState([]);
  const [followers, setFollowers] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  const fetchFeed = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [feed, profile] = await Promise.all([
        api.get("/api/feed"),
        api.get(`/api/profile/${user.id}`),
      ]);
      setPosts(feed.posts || feed.data || feed || []);
      setFollowers(profile.followers || []);
    } catch (err) {
      setError(err.message || "Could not load your feed.");
    } finally {
      setLoading(false);
    }
  }, [user?.id]);

  useEffect(() => {
    if (!authLoading && !isAuthenticated) router.push("/login");
  }, [authLoading, isAuthenticated, router]);

  useEffect(() => {
    if (isAuthenticated && user?.id) fetchFeed();
  }, [isAuthenticated, user?.id, fetchFeed]);

  if (authLoading || !isAuthenticated) return null;

  return (
    <main className="content-column feed-page">
      <div className="page-heading">
        <p className="eyebrow">Your network</p>
        <h1>Feed</h1>
      </div>
      <CreatePostForm
        followers={followers}
        onPostCreated={(post) => setPosts((current) => [post, ...current])}
      />
      {loading ? (
        <p>Loading feed...</p>
      ) : error ? (
        <div className="empty-state">
          <p className="error-message">{error}</p>
          <button className="button-secondary" onClick={fetchFeed}>
            Try again
          </button>
        </div>
      ) : posts.length === 0 ? (
        <div className="empty-state">
          <p>No posts yet. Be the first to share something.</p>
        </div>
      ) : (
        posts.map((post) => <PostCard key={post.id} post={post} />)
      )}
    </main>
  );
}
