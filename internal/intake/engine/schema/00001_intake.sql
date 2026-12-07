-- +goose Up
-- One Intake run: a snapshot of another media manager's database, read,
-- previewed and brought in. mappings holds what the Admin edits and
-- nothing secret. At most one run exists before brought-in.
CREATE TABLE intake_run (
    id BLOB PRIMARY KEY NOT NULL,
    source TEXT NOT NULL CHECK (source IN ('slipstream-v1')),
    node_id BLOB NOT NULL,
    path TEXT NOT NULL,
    snapshot_at INTEGER,
    state TEXT NOT NULL CHECK (state IN ('reading', 'refused', 'fetching', 'ready', 'bringing-in', 'brought-in')),
    reason TEXT CHECK ((reason IS NULL) = (state <> 'refused')),
    mappings TEXT NOT NULL DEFAULT '{}',
    created_by BLOB,
    started_at INTEGER,
    ended_at INTEGER
) STRICT;
CREATE UNIQUE INDEX intake_run_open ON intake_run ((1)) WHERE state <> 'brought-in';

-- One row per source row: its outcome, and a reason when it stays behind
-- or comes over changed. target_id is the row it became, set in the Write
-- that writes it. folder is a Work's folder under its mapped root as the
-- root's disk spells it, NULL until found there.
CREATE TABLE intake_row (
    run_id BLOB NOT NULL REFERENCES intake_run (id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind <> ''),
    source_key TEXT NOT NULL,
    label TEXT NOT NULL,
    outcome TEXT NOT NULL CHECK (outcome IN ('bring', 'stay', 'have')),
    reason TEXT CHECK (outcome <> 'stay' OR reason IS NOT NULL),
    target_id BLOB,
    folder TEXT,
    sent TEXT,
    PRIMARY KEY (run_id, kind, source_key)
) STRICT, WITHOUT ROWID;
CREATE INDEX intake_row_target ON intake_row (target_id) WHERE target_id IS NOT NULL;

-- A root that existed when a run was brought in. It is carried-only until
-- a comparison of it finishes after from_at, which sets compared_at.
CREATE TABLE intake_root (
    root_id BLOB PRIMARY KEY NOT NULL REFERENCES roots_root (id) ON DELETE CASCADE,
    from_at INTEGER NOT NULL,
    compared_at INTEGER
) STRICT;
