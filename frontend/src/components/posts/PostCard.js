import { useState } from 'react';
import Link from 'next/link';
import CommentSection from './CommentSection';
import { mediaUrl } from '../../lib/api';

const PRIVACY_LABELS = {
  public: 'Public',
  almost_private: 'Followers only',
  private: 'Specific followers',
};

export default function PostCard({ post }) {
  const [showComments, setShowComments] = useState(false);
  const author = post.author;

  return (
    <article className="post-card">
      <header className="post-header">
        <Link className="post-author" href={`/profile/${author?.id || post.author_id}`}>
          {author ? `${author.first_name} ${author.last_name}` : `User ${post.author_id}`}
        </Link>
        <span className="privacy-label">{PRIVACY_LABELS[post.privacy] || post.privacy}</span>
      </header>

      {post.content && <p className="post-content">{post.content}</p>}
      {post.image_path && <img className="post-image" src={mediaUrl(post.image_path)} alt="Post attachment" />}

      <footer className="post-footer">
        <button className="button-secondary" onClick={() => setShowComments((visible) => !visible)}>
          {showComments ? 'Hide comments' : 'Show comments'}
        </button>
      </footer>
      {showComments && <CommentSection postId={post.id} />}
    </article>
  );
}
