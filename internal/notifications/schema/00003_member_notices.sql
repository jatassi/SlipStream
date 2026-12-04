-- +goose Up
CREATE TABLE notifications_connection_next (
    id BLOB PRIMARY KEY NOT NULL,
    name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    provider TEXT NOT NULL,
    is_on INTEGER NOT NULL CHECK (is_on IN (0, 1)),
    on_at INTEGER NOT NULL,
    events TEXT NOT NULL CHECK (json_valid(events) AND json_type(events) = 'array'),
    warnings INTEGER NOT NULL CHECK (warnings IN (0, 1)),
    posters INTEGER NOT NULL CHECK (posters IN (0, 1)),
    node_id BLOB REFERENCES nodes_node (id),
    settings TEXT NOT NULL CHECK (json_valid(settings) AND json_type(settings) = 'object'),
    secrets_sealed BLOB,
    revision INTEGER NOT NULL CHECK (revision >= 1),
    created_at INTEGER NOT NULL,
    -- The Account a Member connection belongs to; NULL for the Admins'.
    owner_id BLOB REFERENCES identity_account (id) ON DELETE CASCADE,
    CHECK ((provider = 'script') = (node_id IS NOT NULL)),
    CHECK (owner_id IS NULL OR provider <> 'script'),
    CHECK (owner_id IS NULL OR warnings = 0),
    CHECK (owner_id IS NULL OR provider <> 'email' OR (settings = '{}' AND secrets_sealed IS NULL))
) STRICT;

INSERT INTO notifications_connection_next
    (id, name, provider, is_on, on_at, events, warnings, posters, node_id, settings, secrets_sealed, revision, created_at, owner_id)
SELECT id, name, provider, is_on, on_at, events, warnings, posters, node_id, settings, secrets_sealed, revision, created_at, NULL
FROM notifications_connection;

DROP TABLE notifications_connection;
ALTER TABLE notifications_connection_next RENAME TO notifications_connection;

CREATE INDEX notifications_connection_node ON notifications_connection (node_id) WHERE node_id IS NOT NULL;
CREATE INDEX notifications_connection_owner ON notifications_connection (owner_id) WHERE owner_id IS NOT NULL;
-- The Admins' connections, by name: what every pass loads.
CREATE INDEX notifications_connection_admins ON notifications_connection (name) WHERE owner_id IS NULL;
-- Names are unique per owner, the Admins as one owner; the built-in Email stays out.
CREATE UNIQUE INDEX notifications_connection_name
    ON notifications_connection (coalesce(owner_id, x''), name)
    WHERE owner_id IS NULL OR provider <> 'email';
-- An Account has at most one Email.
CREATE UNIQUE INDEX notifications_connection_email
    ON notifications_connection (owner_id)
    WHERE owner_id IS NOT NULL AND provider = 'email';

ALTER TABLE notifications_pending ADD COLUMN fold TEXT CHECK (fold IS NULL OR fold <> '');
CREATE UNIQUE INDEX notifications_pending_fold ON notifications_pending (fold) WHERE fold IS NOT NULL;

CREATE TABLE notifications_pending_reader (
    event_id INTEGER NOT NULL REFERENCES notifications_pending (event_id) ON DELETE CASCADE,
    account_id BLOB NOT NULL REFERENCES identity_account (id) ON DELETE CASCADE,
    PRIMARY KEY (event_id, account_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX notifications_pending_reader_account ON notifications_pending_reader (account_id);

CREATE TABLE notifications_member_shown (
    seq INTEGER PRIMARY KEY AUTOINCREMENT,
    account_id BLOB NOT NULL REFERENCES identity_account (id) ON DELETE CASCADE,
    event_id INTEGER NOT NULL REFERENCES history_event (id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind <> ''),
    at INTEGER NOT NULL,
    shown_at INTEGER NOT NULL,
    UNIQUE (account_id, event_id)
) STRICT;
CREATE INDEX notifications_member_shown_event ON notifications_member_shown (event_id);
CREATE INDEX notifications_member_shown_account ON notifications_member_shown (account_id, seq);

CREATE TABLE notifications_member_seen (
    account_id BLOB PRIMARY KEY NOT NULL REFERENCES identity_account (id) ON DELETE CASCADE,
    seq INTEGER NOT NULL CHECK (seq >= 0)
) STRICT, WITHOUT ROWID;

ALTER TABLE notifications_settings ADD COLUMN member_local INTEGER CHECK (member_local IN (0, 1));
