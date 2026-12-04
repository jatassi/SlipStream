-- +goose Up
-- The TRaSH Guides section's one stored setting, "Changes from TRaSH
-- Guides": take is NULL at its default, Apply automatically. The check's
-- cadence is the task's, which tasks stores.
CREATE TABLE trash_settings (
    id INTEGER PRIMARY KEY NOT NULL CHECK (id = 1),
    take TEXT CHECK (take IN ('apply', 'review', 'off'))
) STRICT;

INSERT INTO trash_settings (id) VALUES (1);

-- failure is why the latest download from GitHub failed, in words, and
-- NULL once one succeeds. checked_at is the latest one that succeeded.
ALTER TABLE trash_state ADD COLUMN failure TEXT;
