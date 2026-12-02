-- +goose Up
-- S52 (Relay Node). The certificate the Relay Node's TLS end serves, in the
-- Controller's local.db. A Worker carries the empty set. certificates is
-- the only writer of every table here. local.db isn't in a Backup, so a
-- restored Controller orders a new certificate.

-- The one stored state: the served certificate, if any, and the last
-- attempt to get one.
CREATE TABLE certificates_state (
    id INTEGER PRIMARY KEY NOT NULL CHECK (id = 1),
    name TEXT,
    -- A digest of the source settings and the name that made the certificate.
    source_id BLOB,
    chain_pem BLOB,
    key_pem BLOB,
    not_before INTEGER,
    not_after INTEGER,
    -- The ARI id, NULL for files.
    cert_id TEXT,
    window_start INTEGER,
    window_end INTEGER,
    window_read_at INTEGER,
    files_digest BLOB,
    attempt TEXT NOT NULL CHECK (attempt IN ('idle', 'terms', 'failed')),
    cause TEXT,
    cause_host TEXT,
    cause_port INTEGER,
    cause_record TEXT,
    -- NULL on a failed attempt: wait until the settings change.
    retry_at INTEGER,
    terms_url TEXT,
    failed_at INTEGER,
    CHECK ((chain_pem IS NULL) = (key_pem IS NULL)),
    CHECK ((chain_pem IS NULL) = (name IS NULL) AND (chain_pem IS NULL) = (source_id IS NULL)
        AND (chain_pem IS NULL) = (not_after IS NULL) AND (chain_pem IS NULL) = (not_before IS NULL)),
    CHECK ((window_start IS NULL) = (window_end IS NULL) AND (window_start IS NULL) = (window_read_at IS NULL)),
    CHECK ((attempt = 'failed') = (cause IS NOT NULL AND failed_at IS NOT NULL)),
    CHECK ((attempt = 'terms') = (terms_url IS NOT NULL))
) STRICT;

-- The ACME account for each directory the Controller ordered from.
CREATE TABLE certificates_account (
    directory TEXT PRIMARY KEY NOT NULL,
    key_pem BLOB NOT NULL,
    uri TEXT
) STRICT;
