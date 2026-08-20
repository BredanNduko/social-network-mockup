-- Only populated for posts with privacy = 'private'; lists exactly which
-- users are allowed to see the post.
CREATE TABLE IF NOT EXISTS post_audience (
    post_id         INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    allowed_user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, allowed_user_id)
);

-- Reverse lookup: "which private posts can this user see" is used on every
-- feed request.
CREATE INDEX IF NOT EXISTS idx_post_audience_user ON post_audience(allowed_user_id);
