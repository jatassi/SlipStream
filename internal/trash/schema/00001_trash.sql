-- +goose Up
-- A Custom Format, Target or naming template that came from TRaSH Guides.
-- Exactly one local reference is set. A format's or Target's cascades, so
-- deleting it stops tracking it. A naming template names its Content Type
-- and field, and one reset to its default reads as changed here. base is TRaSH Guides' fields as last applied
-- here, a JSON object of canonical JSON values. pick is what the Admin
-- chose when adding a Target.
CREATE TABLE trash_tracking (
    id BLOB PRIMARY KEY NOT NULL,
    app TEXT NOT NULL CHECK (app IN ('radarr', 'sonarr')),
    kind TEXT NOT NULL CHECK (kind IN ('format', 'target', 'naming')),
    upstream TEXT NOT NULL CHECK (upstream <> ''),
    format_id BLOB UNIQUE REFERENCES targets_format (id) ON DELETE CASCADE,
    target_id BLOB UNIQUE REFERENCES targets_target (id) ON DELETE CASCADE,
    naming_type TEXT,
    naming_field TEXT,
    base TEXT NOT NULL CHECK (json_valid(base) AND json_type(base) = 'object'),
    "commit" TEXT NOT NULL CHECK ("commit" <> ''),
    removed INTEGER NOT NULL CHECK (removed IN (0, 1)),
    pick TEXT CHECK (pick IS NULL OR json_valid(pick)),
    UNIQUE (app, kind, upstream),
    UNIQUE (naming_type, naming_field),
    CHECK ((naming_type IS NULL) = (naming_field IS NULL)),
    CHECK ((format_id IS NOT NULL) + (target_id IS NOT NULL) + (naming_type IS NOT NULL) = 1),
    CHECK (kind = CASE WHEN format_id IS NOT NULL THEN 'format' WHEN target_id IS NOT NULL THEN 'target' ELSE 'naming' END),
    CHECK ((pick IS NOT NULL) = (kind = 'target'))
) STRICT;

-- One field waiting for the Admin. field '' is a whole thing removed
-- upstream. theirs is NULL when TRaSH Guides removed the field.
CREATE TABLE trash_review (
    tracking_id BLOB NOT NULL REFERENCES trash_tracking (id) ON DELETE CASCADE,
    field TEXT NOT NULL,
    theirs TEXT CHECK (theirs IS NULL OR json_valid(theirs)),
    "commit" TEXT NOT NULL CHECK ("commit" <> ''),
    conflict INTEGER NOT NULL CHECK (conflict IN (0, 1)),
    reason TEXT NOT NULL,
    PRIMARY KEY (tracking_id, field)
) STRICT;

-- The TRaSH Guides commit the library is compared against. announced is
-- the Reviews the last notification named, a JSON array.
CREATE TABLE trash_state (
    id INTEGER PRIMARY KEY NOT NULL CHECK (id = 1),
    "commit" TEXT NOT NULL CHECK ("commit" <> ''),
    committed_at INTEGER NOT NULL,
    checked_at INTEGER,
    etag TEXT,
    announced TEXT NOT NULL CHECK (json_valid(announced) AND json_type(announced) = 'array')
) STRICT;
