import { useEffect, useState } from "react";
import Link from "next/link";
import CommentSection from "./CommentSection";
import { api, mediaUrl } from "../../lib/api";

const PRIVACY_LABELS = {
  public: "Public",
  almost_private: "Followers only",
  private: "Specific followers",
};

export default function PostCard({ post }) {
  const [showComments, setShowComments] = useState(false);
  const [reactionCount, setReactionCount] = useState(post.reaction_count || 0);
  const [userReacted, setUserReacted] = useState(Boolean(post.user_reacted));
  const [commentCount, setCommentCount] = useState(post.comment_count || 0);
  const [reactionBusy, setReactionBusy] = useState(false);
  const [reactionError, setReactionError] = useState(null);
  const author = post.author;

  useEffect(() => {
    api
      .get(`/api/posts/${post.id}/reactions`)
      .then((state) => {
        setReactionCount(state.reaction_count || 0);
        setUserReacted(Boolean(state.user_reacted));
      })
      .catch((err) =>
        setReactionError(err.message || "Could not load reactions."),
      );
  }, [post.id]);

  useEffect(() => {
    api
      .get(`/api/posts/${post.id}/comments/count`)
      .then((state) => {
        setCommentCount(state.comment_count || 0);
      })
      .catch((err) =>
        setReactionError(err.message || "Could not load comment count."),
      );
  }, [post.id]);

  async function toggleReaction() {
    setReactionBusy(true);
    setReactionError(null);
    const previousReacted = userReacted;
    setUserReacted(!previousReacted);
    setReactionCount((count) =>
      Math.max(0, count + (previousReacted ? -1 : 1)),
    );
    try {
      if (previousReacted) await api.delete(`/api/posts/${post.id}/reactions`);
      else await api.post(`/api/posts/${post.id}/reactions`, {});
    } catch (err) {
      setReactionError(err.message || "Could not update reaction.");
      setUserReacted(previousReacted);
      setReactionCount((count) =>
        Math.max(0, count + (previousReacted ? 1 : -1)),
      );
    } finally {
      setReactionBusy(false);
    }
  }

  return (
    <article className="post-card">
      <header className="post-header">
        <Link
          className="post-author"
          href={`/profile/${author?.id || post.author_id}`}
        >
          {author
            ? `${author.first_name} ${author.last_name}`
            : `User ${post.author_id}`}
        </Link>
        <span className="privacy-label">
          {PRIVACY_LABELS[post.privacy] || post.privacy}
        </span>
      </header>
      {post.content && <p className="post-content">{post.content}</p>}
      {post.image_path && (
        <img
          className="post-image"
          src={mediaUrl(post.image_path)}
          alt="Post attachment"
        />
      )}
      <footer className="post-footer">
        <button
          className={userReacted ? "button-primary" : "button-secondary"}
          onClick={toggleReaction}
          disabled={reactionBusy}
          aria-pressed={userReacted}
        >
          {userReacted ? "Liked" : "Like"}{" "}
          {reactionCount > 0 && `(${reactionCount})`}
        </button>
        <button
          className="button-secondary"
          onClick={() => setShowComments((visible) => !visible)}
        >
          {showComments ? "Hide comments" : `Comments (${commentCount})`}
        </button>
      </footer>
      {reactionError && (
        <p className="error-message" role="alert">
          {reactionError}
        </p>
      )}
      {showComments && (
        <CommentSection postId={post.id} onCountChange={setCommentCount} />
      )}
    </article>
  );
}
