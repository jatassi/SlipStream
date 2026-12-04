-- +goose Up
-- S45 (Remux and added audio on downloads): an adjustment is a Conversion
-- with action 'adjust'. It rewrites one file for its Target's choices,
-- fixed in steps once it is placed. grab_id is the Grab whose file it
-- adjusts, when one brought it.
CREATE TABLE conversions_backfill_next (
    id BLOB PRIMARY KEY NOT NULL,
    profile_id BLOB REFERENCES targets_profile (id) ON DELETE SET NULL,
    target_id BLOB REFERENCES targets_target (id) ON DELETE SET NULL,
    kind TEXT NOT NULL CHECK (kind IN ('backfill', 'remake', 'adopted', 'adjust')),
    created_at INTEGER NOT NULL,
    count INTEGER NOT NULL CHECK (count >= 0)
) STRICT;

INSERT INTO conversions_backfill_next (id, profile_id, target_id, kind, created_at, count)
SELECT id, profile_id, target_id, kind, created_at, count FROM conversions_backfill;

DROP TABLE conversions_backfill;
ALTER TABLE conversions_backfill_next RENAME TO conversions_backfill;

CREATE TABLE conversions_conversion_next (
    id BLOB PRIMARY KEY NOT NULL,
    work_id BLOB NOT NULL REFERENCES works_work (id) ON DELETE CASCADE,
    type TEXT NOT NULL,
    items TEXT NOT NULL CHECK (json_valid(items) AND json_type(items) = 'array'),
    edition TEXT NOT NULL,
    source_file_id BLOB REFERENCES files_file (id) ON DELETE SET NULL,
    target_id BLOB REFERENCES targets_target (id) ON DELETE SET NULL,
    version INTEGER NOT NULL CHECK (version >= 1),
    lane TEXT NOT NULL CHECK (lane IN ('moved_up', 'new', 'upgrade', 'backfill')),
    position TEXT NOT NULL CHECK (position <> ''),
    backfill_id BLOB REFERENCES conversions_backfill (id) ON DELETE SET NULL,
    stage TEXT NOT NULL CHECK (stage IN ('queued', 'copying', 'ready', 'running', 'paused', 'checking', 'returning',
        'landing', 'done', 'failed', 'canceled')),
    node_id BLOB REFERENCES nodes_node (id) ON DELETE SET NULL,
    root_id BLOB REFERENCES roots_root (id) ON DELETE SET NULL,
    pin_node_id BLOB REFERENCES nodes_node (id) ON DELETE SET NULL,
    exclude TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(exclude) AND json_type(exclude) = 'array'),
    attempt INTEGER NOT NULL DEFAULT 0 CHECK (attempt >= 0),
    budget_from INTEGER NOT NULL DEFAULT 1 CHECK (budget_from >= 1),
    not_before INTEGER NOT NULL,
    paused_by TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(paused_by) AND json_type(paused_by) = 'array'),
    failure_code TEXT CHECK (failure_code <> ''),
    failure_class TEXT CHECK (failure_class IN ('run', 'source')),
    failure_detail TEXT,
    cancel_why TEXT CHECK (cancel_why IN ('admin', 'not_wanted', 'source_gone', 'import_ended', 'import_declined')),
    snapshot TEXT NOT NULL CHECK (json_valid(snapshot)),
    queued_at INTEGER NOT NULL,
    started_at INTEGER,
    finished_at INTEGER,
    output_file_id BLOB REFERENCES files_file (id) ON DELETE SET NULL,
    action TEXT NOT NULL DEFAULT 'make' CHECK (action IN ('make', 'adjust')),
    steps TEXT CHECK (steps IS NULL OR json_valid(steps)),
    grab_id BLOB REFERENCES grabs_grab (id) ON DELETE SET NULL,
    CHECK ((finished_at IS NULL) = (stage NOT IN ('done', 'canceled'))),
    CHECK (stage NOT IN ('copying', 'ready', 'running', 'paused', 'returning') OR node_id IS NOT NULL),
    CHECK (stage <> 'queued' OR node_id IS NULL),
    CHECK ((stage = 'failed') = (failure_code IS NOT NULL)),
    CHECK ((failure_code IS NULL) = (failure_class IS NULL) AND (failure_code IS NULL) = (failure_detail IS NULL)),
    CHECK ((stage = 'canceled') = (cancel_why IS NOT NULL)),
    CHECK (pin_node_id IS NULL OR stage = 'queued'),
    CHECK (action = 'adjust' OR (steps IS NULL AND grab_id IS NULL))
) STRICT;

INSERT INTO conversions_conversion_next (id, work_id, type, items, edition, source_file_id, target_id, version, lane, position,
    backfill_id, stage, node_id, root_id, pin_node_id, exclude, attempt, budget_from, not_before, paused_by, failure_code,
    failure_class, failure_detail, cancel_why, snapshot, queued_at, started_at, finished_at, output_file_id)
SELECT id, work_id, type, items, edition, source_file_id, target_id, version, lane, position,
    backfill_id, stage, node_id, root_id, pin_node_id, exclude, attempt, budget_from, not_before, paused_by, failure_code,
    failure_class, failure_detail, cancel_why, snapshot, queued_at, started_at, finished_at, output_file_id
FROM conversions_conversion;

DROP TABLE conversions_conversion;
ALTER TABLE conversions_conversion_next RENAME TO conversions_conversion;

CREATE UNIQUE INDEX conversions_conversion_pair ON conversions_conversion (source_file_id, target_id) WHERE finished_at IS NULL AND action = 'make';
CREATE UNIQUE INDEX conversions_conversion_adjust ON conversions_conversion (source_file_id) WHERE finished_at IS NULL AND action = 'adjust';
CREATE UNIQUE INDEX conversions_conversion_order ON conversions_conversion (lane, position) WHERE finished_at IS NULL;
CREATE INDEX conversions_conversion_due ON conversions_conversion (finished_at, not_before);
CREATE INDEX conversions_conversion_node ON conversions_conversion (node_id) WHERE node_id IS NOT NULL;
CREATE INDEX conversions_conversion_work ON conversions_conversion (work_id, finished_at);
CREATE INDEX conversions_conversion_source ON conversions_conversion (source_file_id);
CREATE INDEX conversions_conversion_output ON conversions_conversion (output_file_id) WHERE output_file_id IS NOT NULL;
CREATE INDEX conversions_conversion_backfill ON conversions_conversion (backfill_id) WHERE backfill_id IS NOT NULL;
CREATE INDEX conversions_conversion_grab ON conversions_conversion (grab_id);

-- path 'copy' is an adjustment's: it copies every stream it keeps.
CREATE TABLE conversions_attempt_next (
    conversion_id BLOB NOT NULL REFERENCES conversions_conversion (id) ON DELETE CASCADE,
    n INTEGER NOT NULL CHECK (n >= 1),
    node_id BLOB REFERENCES nodes_node (id) ON DELETE SET NULL,
    node_name TEXT NOT NULL,
    path TEXT NOT NULL CHECK (path IN ('hardware', 'hardware_opencl', 'processor', 'copy')),
    api TEXT NOT NULL,
    started_at INTEGER NOT NULL,
    ended_at INTEGER,
    outcome TEXT CHECK (outcome IN ('failed', 'stalled', 'disk_full', 'put_back')),
    code TEXT CHECK (code <> ''),
    class TEXT CHECK (class IN ('run', 'source')),
    tail TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (conversion_id, n),
    CHECK ((ended_at IS NULL) = (outcome IS NULL)),
    CHECK ((code IS NULL) = (class IS NULL)),
    CHECK (code IS NULL OR outcome IS NOT NULL)
) STRICT;

INSERT INTO conversions_attempt_next (conversion_id, n, node_id, node_name, path, api, started_at, ended_at, outcome, code, class, tail)
SELECT conversion_id, n, node_id, node_name, path, api, started_at, ended_at, outcome, code, class, tail FROM conversions_attempt;

DROP TABLE conversions_attempt;
ALTER TABLE conversions_attempt_next RENAME TO conversions_attempt;

CREATE TABLE conversions_proof_next (
    node_id BLOB NOT NULL REFERENCES nodes_node (id) ON DELETE CASCADE,
    signature TEXT NOT NULL,
    shape TEXT NOT NULL,
    class TEXT NOT NULL,
    path TEXT NOT NULL CHECK (path IN ('hardware', 'hardware_opencl', 'processor', 'copy')),
    api TEXT NOT NULL,
    device TEXT NOT NULL DEFAULT '',
    speed REAL CHECK (speed > 0),
    pauses INTEGER NOT NULL DEFAULT 0 CHECK (pauses IN (0, 1)),
    proven_at INTEGER,
    failed_at INTEGER,
    lost_at INTEGER,
    error TEXT,
    PRIMARY KEY (node_id, signature, shape, class),
    CHECK (proven_at IS NOT NULL OR failed_at IS NOT NULL),
    CHECK (lost_at IS NULL OR proven_at IS NOT NULL),
    CHECK (proven_at IS NULL OR speed IS NOT NULL)
) STRICT;

INSERT INTO conversions_proof_next (node_id, signature, shape, class, path, api, device, speed, pauses, proven_at, failed_at, lost_at, error)
SELECT node_id, signature, shape, class, path, api, device, speed, pauses, proven_at, failed_at, lost_at, error FROM conversions_proof;

DROP TABLE conversions_proof;
ALTER TABLE conversions_proof_next RENAME TO conversions_proof;

-- why 'adjust' is an Admin's pick of file_id; 'adjusted' is a Work whose
-- adjusted file landed.
CREATE TABLE conversions_nudge_next (
    id INTEGER PRIMARY KEY NOT NULL,
    work_id BLOB NOT NULL REFERENCES works_work (id) ON DELETE CASCADE,
    why TEXT NOT NULL CHECK (why IN ('new', 'adopted', 'profile', 'remake', 'changed', 'adjust', 'adjusted')),
    since INTEGER NOT NULL,
    backfill_id BLOB,
    created_at INTEGER NOT NULL,
    file_id BLOB REFERENCES files_file (id) ON DELETE CASCADE,
    CHECK ((why = 'adjust') = (file_id IS NOT NULL))
) STRICT;

INSERT INTO conversions_nudge_next (id, work_id, why, since, backfill_id, created_at)
SELECT id, work_id, why, since, backfill_id, created_at FROM conversions_nudge;

DROP TABLE conversions_nudge;
ALTER TABLE conversions_nudge_next RENAME TO conversions_nudge;

CREATE INDEX conversions_nudge_work ON conversions_nudge (work_id);
CREATE INDEX conversions_nudge_file ON conversions_nudge (file_id);

-- Source bytes per second of wall time of the Node's adjustments.
ALTER TABLE conversions_node ADD COLUMN adjust_rate REAL CHECK (adjust_rate IS NULL OR adjust_rate > 0);
