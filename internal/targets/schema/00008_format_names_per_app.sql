-- +goose Up
-- S53 (TRaSH Guides import): a Radarr and a Sonarr Custom Format of one
-- name both keep it, so names are unique case-insensitively within a
-- dialect. SQLite drops a column's UNIQUE only by rebuilding the table.
CREATE TABLE targets_format_next (
    id BLOB PRIMARY KEY NOT NULL,
    name TEXT NOT NULL CHECK (name <> ''),
    name_folded TEXT NOT NULL,
    include_when_renaming INTEGER NOT NULL CHECK (include_when_renaming IN (0, 1)),
    dialect TEXT NOT NULL CHECK (dialect IN ('radarr', 'sonarr', 'slipstream')),
    conditions TEXT NOT NULL CHECK (json_valid(conditions) AND json_type(conditions) = 'array'),
    source BLOB,
    revision INTEGER NOT NULL CHECK (revision >= 1),
    timeouts INTEGER NOT NULL DEFAULT 0 CHECK (timeouts >= 0),
    created_at INTEGER NOT NULL,
    UNIQUE (dialect, name_folded)
) STRICT;

INSERT INTO targets_format_next (id, name, name_folded, include_when_renaming, dialect, conditions, source, revision, timeouts, created_at)
SELECT id, name, name_folded, include_when_renaming, dialect, conditions, source, revision, timeouts, created_at FROM targets_format;

DROP TABLE targets_format;
ALTER TABLE targets_format_next RENAME TO targets_format;
