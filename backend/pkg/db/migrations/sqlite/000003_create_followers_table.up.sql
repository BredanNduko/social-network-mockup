CREATE TABLE IF NOT EXISTS followers (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    follower_id INTEGER  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    followee_id INTEGER  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status      TEXT     NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted')),
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (follower_id, followee_id),
    CHECK (follower_id != followee_id)
);

-- Fast lookup of "who follows me / do they have an accepted follow" for
-- profile + almost_private post visibility checks.
CREATE INDEX IF NOT EXISTS idx_followers_followee_status ON followers(followee_id, status);
-- Fast lookup of "who am I following" for feed queries.
CREATE INDEX IF NOT EXISTS idx_followers_follower ON followers(follower_id);
