-- +goose Up
-- S52 (Relay Node). The Relaying Role's Controller state. relaying is the
-- only writer of every table here, and the mover the only writer of
-- relaying_served.

-- The Node whose address DNS names. Empty until the mover sees the first
-- holder. A move is pending while it names a Node that isn't the Relaying
-- holder, and the Relaying owner's Held reads it.
CREATE TABLE relaying_served (
    id INTEGER PRIMARY KEY NOT NULL CHECK (id = 1),
    node_id BLOB REFERENCES nodes_node (id),
    served_at INTEGER NOT NULL
) STRICT;
INSERT INTO relaying_served (id, served_at) VALUES (1, 0);

-- Bytes each Relay Node forwarded per UTC day, 31 days kept.
CREATE TABLE relaying_traffic (
    node_id BLOB NOT NULL REFERENCES nodes_node (id),
    day TEXT NOT NULL CHECK (day GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    in_bytes INTEGER NOT NULL CHECK (in_bytes >= 0),
    out_bytes INTEGER NOT NULL CHECK (out_bytes >= 0),
    PRIMARY KEY (node_id, day)
) STRICT;
