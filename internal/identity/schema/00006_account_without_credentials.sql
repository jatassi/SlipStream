-- +goose Up
-- S54 (Import engine and import from v1): an Account brought in from v1 may
-- have no email and has no PIN until a Reset link sets one.
CREATE TABLE identity_account_new (
    id BLOB PRIMARY KEY NOT NULL,
    email TEXT UNIQUE,
    display_name TEXT NOT NULL,
    admin INTEGER NOT NULL CHECK (admin IN (0, 1)),
    pin_hash TEXT,
    created_at INTEGER NOT NULL,
    disabled_at INTEGER,
    pin_failures INTEGER NOT NULL DEFAULT 0 CHECK (pin_failures >= 0),
    pin_wait_until INTEGER,
    pin_disabled_at INTEGER,
    key_prompt TEXT NOT NULL DEFAULT 'ask' CHECK (key_prompt IN ('ask', 'never')),
    last_sign_in_at INTEGER
) STRICT;

INSERT INTO identity_account_new
SELECT id, email, display_name, admin, pin_hash, created_at, disabled_at, pin_failures,
    pin_wait_until, pin_disabled_at, key_prompt, last_sign_in_at
FROM identity_account;

DROP TABLE identity_account;

ALTER TABLE identity_account_new RENAME TO identity_account;
