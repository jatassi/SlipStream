-- +goose Up
-- S41 (Member portal): a Member's own choices. No row: every choice on.
CREATE TABLE requests_member_settings (
    account_id BLOB PRIMARY KEY NOT NULL REFERENCES identity_account (id) ON DELETE CASCADE,
    email_when_ready INTEGER NOT NULL DEFAULT 1 CHECK (email_when_ready IN (0, 1))
) STRICT;
