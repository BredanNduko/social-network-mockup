ALTER TABLE posts ADD COLUMN group_id TEXT REFERENCES groups(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS idx_posts_group_created ON posts(group_id, created_at DESC);