DROP INDEX IF EXISTS idx_groups_privacy;

CREATE TABLE groups_old (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    creator_id TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (creator_id) REFERENCES users(id) ON DELETE CASCADE
);
INSERT INTO groups_old (id, title, description, creator_id, created_at)
SELECT id, title, description, creator_id, created_at FROM groups;
DROP TABLE groups;
ALTER TABLE groups_old RENAME TO groups;
