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

  return (
    <article>
      <header>
        <strong>
          <Link href={`/profile/${post.author?.id || post.author_id}`}>
            {post.author?.first_name || `User ${post.author_id}`}
            {post.author?.last_name ? ` ${post.author.last_name}` : ''}
          </Link>
        </strong>
        <span>{PRIVACY_LABELS[post.privacy] || post.privacy}</span>
      </header>

      <p>{post.content}</p>
      {post.image_path && <img src={mediaUrl(post.image_path)} alt="Post attachment" width={400} />}

      <footer>
        <button onClick={() => setShowComments((s) => !s)}>
          {showComments ? 'Hide comments' : 'Show comments'}
        </button>
      </footer>

      {showComments && <CommentSection postId={post.id} />}
    </article>
  );
}