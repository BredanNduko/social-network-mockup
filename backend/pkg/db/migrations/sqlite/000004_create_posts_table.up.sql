CREATE TABLE IF NOT EXISTS posts (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    author_id  INTEGER  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content    TEXT     NOT NULL DEFAULT '',
    image_path TEXT,
    privacy    TEXT     NOT NULL DEFAULT 'public' CHECK (privacy IN ('public', 'almost_private', 'private')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Feed queries filter/sort by author and recency.
CREATE INDEX IF NOT EXISTS idx_posts_author_created ON posts(author_id, created_at DESC);
-- Feed queries also filter by privacy level.
CREATE INDEX IF NOT EXISTS idx_posts_privacy ON posts(privacy);
