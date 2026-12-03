-- +goose Up
-- S50 (Handover). The Controller's generation: each Handover Write raises
-- it, a notice carries it, and a Welcome names it. handover_id and
-- handover_outcome stamp the last change this library recorded, so the
-- Handover Write and home's abort Write each run once. announce_from is set
-- while "Controller changed" waits for nas's first control start to record
-- it.
CREATE TABLE nodes_generation (
    id INTEGER PRIMARY KEY NOT NULL CHECK (id = 1),
    generation INTEGER NOT NULL CHECK (generation >= 0),
    handover_id TEXT CHECK (handover_id IS NULL OR (length(handover_id) = 32 AND handover_id NOT GLOB '*[^0-9a-f]*')),
    handover_outcome TEXT CHECK (handover_outcome IN ('changed', 'failed')),
    announce_by TEXT NOT NULL,
    announce_from BLOB REFERENCES nodes_node (id),
    CHECK ((handover_id IS NULL) = (handover_outcome IS NULL)),
    CHECK (announce_from IS NULL OR handover_outcome = 'changed'),
    CHECK (announce_from IS NOT NULL OR announce_by = '')
) STRICT;

INSERT INTO nodes_generation (id, generation, handover_id, handover_outcome, announce_by, announce_from)
VALUES (1, 0, NULL, NULL, '', NULL);

-- Nodes yet to connect after a change, and the Node whose notice moves them.
CREATE TABLE nodes_following (
    node_id BLOB PRIMARY KEY NOT NULL REFERENCES nodes_node (id),
    redirector_id BLOB NOT NULL REFERENCES nodes_node (id),
    generation INTEGER NOT NULL CHECK (generation > 0),
    CHECK (node_id <> redirector_id)
) STRICT;

CREATE INDEX nodes_following_redirector ON nodes_following (redirector_id, node_id);

-- The Time zone setting: an IANA name, or '' for the Controller's clock.
ALTER TABLE nodes_settings ADD COLUMN time_zone TEXT NOT NULL DEFAULT '' CHECK (length(time_zone) <= 64);
