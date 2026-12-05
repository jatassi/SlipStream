-- +goose Up
CREATE TABLE requests_level (
    request_id BLOB NOT NULL REFERENCES requests_request (id) ON DELETE CASCADE,
    level TEXT NOT NULL CHECK (level <> ''),
    ready_at INTEGER NOT NULL,
    -- The due time of the notice window the level joined.
    notice_due_at INTEGER NOT NULL,
    PRIMARY KEY (request_id, level),
    CHECK (notice_due_at >= ready_at)
) STRICT, WITHOUT ROWID;

ALTER TABLE requests_settings ADD COLUMN ready_wait_seconds INTEGER
    CHECK (ready_wait_seconds BETWEEN 0 AND 86400);

-- A Member who turned the ready email off wanted no email: an Email with nothing on.
INSERT INTO notifications_connection
    (id, name, provider, is_on, on_at, events, warnings, posters, node_id, settings, secrets_sealed, revision, created_at, owner_id)
SELECT randomblob(16), 'Email', 'email', 1, a.created_at, '[]', 0, 0, NULL, '{}', NULL, 1, a.created_at, a.id
FROM requests_member_settings m
JOIN identity_account a ON a.id = m.account_id
WHERE m.email_when_ready = 0
  AND NOT EXISTS (SELECT 1 FROM notifications_connection c WHERE c.owner_id = a.id AND c.provider = 'email');

DROP TABLE requests_member_settings;
