-- +goose Up
-- S52 (Relay Node) adds the relay route, 5: both ends open their lanes to
-- the Relay Node, which splices them. transfers_pair is rebuilt with the
-- widened CHECK, keeping every row.
CREATE TABLE transfers_pair_next (
    source_node BLOB NOT NULL REFERENCES nodes_node (id),
    destination_node BLOB NOT NULL REFERENCES nodes_node (id),
    -- Bytes a second, exponentially weighted.
    rate INTEGER NOT NULL CHECK (rate >= 0),
    rate_at INTEGER NOT NULL,
    route INTEGER CHECK (route IN (1, 2, 3, 5)),
    route_at INTEGER,
    PRIMARY KEY (source_node, destination_node),
    CHECK ((route IS NULL) = (route_at IS NULL))
) STRICT;

INSERT INTO transfers_pair_next (source_node, destination_node, rate, rate_at, route, route_at)
SELECT source_node, destination_node, rate, rate_at, route, route_at FROM transfers_pair;

DROP TABLE transfers_pair;
ALTER TABLE transfers_pair_next RENAME TO transfers_pair;
