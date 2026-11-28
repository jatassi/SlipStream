-- +goose Up
-- S40 (Requests and approval). A Request's approval queues its Items in
-- lane 20 under the trigger request. The three queue tables are rebuilt
-- with their CHECKs widened and every id kept. The migration connection
-- runs with foreign keys off, so the tables that reference grabs_search
-- and grabs_due keep their rows.

CREATE TABLE grabs_search_next (
    id BLOB PRIMARY KEY NOT NULL,
    work_id BLOB NOT NULL REFERENCES works_work (id) ON DELETE CASCADE,
    group_key TEXT CHECK (group_key IS NULL OR length(group_key) BETWEEN 3 AND 200),
    lane INTEGER CHECK (lane IN (10, 20, 30, 40)),
    trigger TEXT CHECK (trigger IN ('search', 'search_all', 'add', 'monitor', 'profile', 'editions', 'release_date', 'refresh',
        'backlog', 'failed_grab', 'rss', 'request')),
    include_gone INTEGER NOT NULL DEFAULT 0 CHECK (include_gone IN (0, 1)),
    phase INTEGER NOT NULL DEFAULT 1 CHECK (phase IN (1, 2)),
    manual_id BLOB REFERENCES grabs_manual (id) ON DELETE CASCADE,
    started_at INTEGER NOT NULL,
    finished_at INTEGER,
    outcome TEXT CHECK (outcome IN ('grabbed', 'waiting', 'nothing_found', 'nothing_acceptable', 'no_indexer', 'no_root',
        'listed')),
    candidates INTEGER NOT NULL DEFAULT 0 CHECK (candidates >= 0),
    grabs INTEGER NOT NULL DEFAULT 0 CHECK (grabs >= 0),
    notes TEXT CHECK (notes IS NULL OR json_valid(notes)),
    CHECK ((finished_at IS NULL) = (outcome IS NULL)),
    CHECK (outcome IS NULL OR (outcome = 'grabbed') = (grabs > 0)),
    CHECK (CASE
        WHEN manual_id IS NOT NULL THEN group_key IS NULL AND lane IS NULL AND trigger IS NULL AND include_gone = 0 AND phase = 1
            AND (outcome IS NULL OR outcome = 'listed')
        WHEN trigger = 'rss' THEN group_key IS NULL AND lane IS NULL AND include_gone = 0 AND phase = 1 AND outcome IS NOT NULL
            AND outcome NOT IN ('listed', 'no_indexer', 'no_root')
        ELSE group_key IS NOT NULL AND lane IS NOT NULL AND trigger IS NOT NULL AND (outcome IS NULL OR outcome <> 'listed')
    END)
) STRICT;

INSERT INTO grabs_search_next (id, work_id, group_key, lane, trigger, include_gone, phase, manual_id, started_at, finished_at,
    outcome, candidates, grabs, notes)
SELECT id, work_id, group_key, lane, trigger, include_gone, phase, manual_id, started_at, finished_at,
    outcome, candidates, grabs, notes
FROM grabs_search;

DROP TABLE grabs_search;
ALTER TABLE grabs_search_next RENAME TO grabs_search;

CREATE INDEX grabs_search_work_id ON grabs_search (work_id, started_at);
CREATE INDEX grabs_search_open ON grabs_search (finished_at, started_at);
CREATE INDEX grabs_search_group ON grabs_search (work_id, group_key, finished_at) WHERE manual_id IS NULL;
CREATE INDEX grabs_search_manual_id ON grabs_search (manual_id);

CREATE TABLE grabs_nudge_next (
    id INTEGER PRIMARY KEY,
    work_id BLOB NOT NULL REFERENCES works_work (id) ON DELETE CASCADE,
    trigger TEXT NOT NULL CHECK (trigger IN ('search', 'search_all', 'add', 'monitor', 'profile', 'editions', 'retarget',
        'release_date', 'refresh', 'backlog', 'failed_grab', 'request')),
    lane INTEGER CHECK (lane IN (10, 20, 30, 40)),
    items TEXT CHECK (items IS NULL OR (json_valid(items) AND json_type(items) = 'array')),
    created_at INTEGER NOT NULL
) STRICT;

INSERT INTO grabs_nudge_next (id, work_id, trigger, lane, items, created_at)
SELECT id, work_id, trigger, lane, items, created_at FROM grabs_nudge;

DROP TABLE grabs_nudge;
ALTER TABLE grabs_nudge_next RENAME TO grabs_nudge;

CREATE INDEX grabs_nudge_work_id ON grabs_nudge (work_id);

CREATE TABLE grabs_due_next (
    work_id BLOB NOT NULL REFERENCES works_work (id) ON DELETE CASCADE,
    group_key TEXT NOT NULL CHECK (length(group_key) BETWEEN 3 AND 200),
    lane INTEGER CHECK (lane IN (10, 20, 30, 40)),
    queued_at INTEGER,
    trigger TEXT CHECK (trigger IN ('search', 'search_all', 'add', 'monitor', 'profile', 'editions', 'release_date', 'refresh',
        'backlog', 'failed_grab', 'request')),
    include_gone INTEGER NOT NULL DEFAULT 0 CHECK (include_gone IN (0, 1)),
    upgrade_only INTEGER NOT NULL DEFAULT 0 CHECK (upgrade_only IN (0, 1)),
    fresh INTEGER NOT NULL DEFAULT 0 CHECK (fresh IN (0, 1)),
    released_at INTEGER,
    due_at INTEGER NOT NULL,
    gap_seconds INTEGER NOT NULL CHECK (gap_seconds BETWEEN 3600 AND 7776000),
    search_id BLOB REFERENCES grabs_search (id) ON DELETE SET NULL,
    changed_at INTEGER NOT NULL,
    PRIMARY KEY (work_id, group_key),
    CHECK ((lane IS NULL) = (queued_at IS NULL) AND (lane IS NULL) = (trigger IS NULL)),
    CHECK (lane IS NOT NULL OR include_gone = 0)
) STRICT, WITHOUT ROWID;

INSERT INTO grabs_due_next (work_id, group_key, lane, queued_at, trigger, include_gone, upgrade_only, fresh, released_at, due_at,
    gap_seconds, search_id, changed_at)
SELECT work_id, group_key, lane, queued_at, trigger, include_gone, upgrade_only, fresh, released_at, due_at,
    gap_seconds, search_id, changed_at
FROM grabs_due;

DROP TABLE grabs_due;
ALTER TABLE grabs_due_next RENAME TO grabs_due;

CREATE INDEX grabs_due_queue ON grabs_due (lane, upgrade_only, fresh DESC, released_at DESC, queued_at)
    WHERE lane IS NOT NULL AND search_id IS NULL;
CREATE INDEX grabs_due_due_at ON grabs_due (due_at) WHERE lane IS NULL;
CREATE INDEX grabs_due_search_id ON grabs_due (search_id) WHERE search_id IS NOT NULL;
