CREATE TABLE IF NOT EXISTS group_invitations (
    id TEXT PRIMARY KEY,
    group_id TEXT NOT NULL,
    invited_by TEXT NOT NULL,
    invited_user_id TEXT NOT NULL,
    type TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
    FOREIGN KEY (invited_by) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (invited_user_id) REFERENCES users(id) ON DELETE CASCADE,
    CHECK (type IN ('invite', 'join_request')),
    CHECK (status IN ('pending', 'accepted', 'declined'))
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_group_invitation_pending
    ON group_invitations(group_id, invited_user_id, type)
    WHERE status = 'pending';

CREATE INDEX IF NOT EXISTS idx_group_invitations_user_status
    ON group_invitations(invited_user_id, status);

CREATE INDEX IF NOT EXISTS idx_group_invitations_group_status
    ON group_invitations(group_id, status);
