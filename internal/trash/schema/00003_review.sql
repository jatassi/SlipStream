-- +goose Up
-- "Ask me first" became "Let me review first", stored as review.
CREATE TABLE trash_settings_new (
    id INTEGER PRIMARY KEY NOT NULL CHECK (id = 1),
    take TEXT CHECK (take IN ('apply', 'review', 'off'))
) STRICT;

INSERT INTO trash_settings_new (id, take)
SELECT id, CASE take WHEN 'ask' THEN 'review' ELSE take END FROM trash_settings;

DROP TABLE trash_settings;
ALTER TABLE trash_settings_new RENAME TO trash_settings;
