-- +goose Up
CREATE TABLE requests_request (
    id            BLOB PRIMARY KEY NOT NULL,
    content_type  TEXT NOT NULL CHECK (content_type <> ''),
    work_key      TEXT NOT NULL CHECK (work_key <> ''),
    work_id       BLOB REFERENCES works_work (id) ON DELETE SET NULL,
    label         TEXT NOT NULL CHECK (label <> ''),
    poster_source TEXT CHECK (poster_source IS NULL OR poster_source <> ''),
    poster_path   TEXT CHECK (poster_path IS NULL OR poster_path <> ''),
    account_id    BLOB REFERENCES identity_account (id) ON DELETE SET NULL,
    note          TEXT CHECK (note IS NULL OR length(note) BETWEEN 1 AND 200),
    future        INTEGER NOT NULL CHECK (future IN (0, 1)),
    made_at       INTEGER NOT NULL,
    decision      TEXT NOT NULL CHECK (decision IN ('pending', 'approved', 'denied')),
    approval      TEXT CHECK (approval IN ('admin', 'auto', 'own', 'library')),
    decided_by    BLOB REFERENCES identity_account (id) ON DELETE SET NULL,
    decided_at    INTEGER,
    reason        TEXT CHECK (reason IS NULL OR length(reason) BETWEEN 1 AND 200),
    blocked       TEXT CHECK (blocked IN ('type_off', 'no_root')),
    passed_at     INTEGER,
    available_at  INTEGER,
    delayed_at    INTEGER,
    CHECK ((poster_source IS NULL) = (poster_path IS NULL)),
    CHECK ((decision = 'approved') = (approval IS NOT NULL)),
    CHECK ((decision = 'pending') = (decided_at IS NULL)),
    CHECK (decision <> 'denied' OR reason IS NOT NULL),
    CHECK (blocked IS NULL OR decision = 'pending'),
    CHECK (decision = 'approved' OR (available_at IS NULL AND delayed_at IS NULL)),
    CHECK (decided_by IS NULL OR decision = 'denied' OR approval IN ('admin', 'own'))
) STRICT;

CREATE INDEX requests_request_key ON requests_request (content_type, work_key);
CREATE INDEX requests_request_work ON requests_request (work_id) WHERE work_id IS NOT NULL;
CREATE INDEX requests_request_account ON requests_request (account_id);
CREATE INDEX requests_request_decided_by ON requests_request (decided_by) WHERE decided_by IS NOT NULL;
CREATE INDEX requests_request_auto ON requests_request (account_id, content_type, made_at)
    WHERE approval = 'auto' AND passed_at IS NULL;

-- No rows is the whole Work. label and parent_label are the catalog's
-- words at create; parent_* is an Item pick's level.
CREATE TABLE requests_pick (
    request_id   BLOB NOT NULL REFERENCES requests_request (id) ON DELETE CASCADE,
    level_key    TEXT CHECK (level_key IS NULL OR level_key <> ''),
    item_key     TEXT CHECK (item_key IS NULL OR item_key <> ''),
    label        TEXT NOT NULL CHECK (label <> ''),
    parent_key   TEXT CHECK (parent_key IS NULL OR parent_key <> ''),
    parent_label TEXT CHECK (parent_label IS NULL OR parent_label <> ''),
    CHECK ((level_key IS NULL) <> (item_key IS NULL)),
    CHECK (level_key IS NULL OR parent_key IS NULL),
    CHECK ((parent_key IS NULL) = (parent_label IS NULL))
) STRICT;

CREATE UNIQUE INDEX requests_pick_level ON requests_pick (request_id, level_key) WHERE level_key IS NOT NULL;
CREATE UNIQUE INDEX requests_pick_item ON requests_pick (request_id, item_key) WHERE item_key IS NOT NULL;

CREATE TABLE requests_watcher (
    request_id BLOB NOT NULL REFERENCES requests_request (id) ON DELETE CASCADE,
    account_id BLOB NOT NULL REFERENCES identity_account (id) ON DELETE CASCADE,
    watched_at INTEGER NOT NULL,
    PRIMARY KEY (request_id, account_id)
) STRICT;

CREATE INDEX requests_watcher_account ON requests_watcher (account_id);

-- No row: auto-approve off, every default. limits maps a Content Type to
-- a weekly count or null (No limit); a type left out uses the default (R11).
CREATE TABLE requests_member (
    account_id   BLOB PRIMARY KEY NOT NULL REFERENCES identity_account (id) ON DELETE CASCADE,
    auto_approve INTEGER NOT NULL CHECK (auto_approve IN (0, 1)),
    limits       TEXT NOT NULL DEFAULT '{}' CHECK (json_valid(limits) AND json_type(limits) = 'object')
) STRICT;

-- No row: 5. weekly NULL: No limit.
CREATE TABLE requests_default_limit (
    content_type TEXT PRIMARY KEY NOT NULL CHECK (content_type <> ''),
    weekly       INTEGER CHECK (weekly IS NULL OR weekly BETWEEN 0 AND 100)
) STRICT;

-- One row of overrides; NULL is the default.
CREATE TABLE requests_settings (
    id                    INTEGER PRIMARY KEY CHECK (id = 1),
    open                  INTEGER CHECK (open IN (0, 1)),
    delayed_after_seconds INTEGER CHECK (delayed_after_seconds BETWEEN 86400 AND 2592000),
    longest_gap_seconds   INTEGER CHECK (longest_gap_seconds BETWEEN 3600 AND 604800),
    searches_a_minute     INTEGER CHECK (searches_a_minute BETWEEN 1 AND 600)
) STRICT;

INSERT INTO requests_settings (id) VALUES (1);
