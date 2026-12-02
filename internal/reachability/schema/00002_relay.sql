-- +goose Up
-- S52 (Relay Node). An Exposure can go through the Relay Node, and a named
-- port is an Exposure that only the relay carries: a transport and public
-- port on the relay, forwarded to a local address on a target Node.
-- reachability stays the only writer. SQLite can't change the kind CHECK in
-- place, so the table is rebuilt; this connection runs with foreign keys
-- off, so the results and their reference survive the rename.

CREATE TABLE reachability_exposure_next (
    id BLOB PRIMARY KEY NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('ui-portal', 'media-server', 'named-port')),
    server_id BLOB REFERENCES mediaservers_server (id) ON DELETE CASCADE,
    public TEXT,
    wanted_at INTEGER NOT NULL,
    server_facts TEXT CHECK (server_facts IS NULL OR json_valid(server_facts)),
    server_observed_at INTEGER,
    server_digest BLOB,
    -- Through the Relay Node, always on for a named port.
    relayed INTEGER NOT NULL DEFAULT 0 CHECK (relayed IN (0, 1)),
    transport TEXT CHECK (transport IN ('tcp', 'udp')),
    public_port INTEGER CHECK (public_port BETWEEN 1 AND 65535),
    -- A removed target's named ports are deleted when reachability sees the
    -- removal, as its other rows are.
    target_node_id BLOB REFERENCES nodes_node (id),
    -- host:port on the target.
    local_addr TEXT,
    CHECK ((kind = 'ui-portal' AND server_id IS NULL AND public IS NULL AND server_facts IS NULL AND server_digest IS NULL
            AND transport IS NULL AND public_port IS NULL AND target_node_id IS NULL AND local_addr IS NULL)
        OR (kind = 'media-server' AND server_id IS NOT NULL AND public IS NOT NULL
            AND transport IS NULL AND public_port IS NULL AND target_node_id IS NULL AND local_addr IS NULL)
        OR (kind = 'named-port' AND server_id IS NULL AND public IS NULL AND server_facts IS NULL AND server_digest IS NULL
            AND relayed = 1 AND transport IS NOT NULL AND public_port IS NOT NULL
            AND target_node_id IS NOT NULL AND local_addr IS NOT NULL)),
    CHECK ((server_facts IS NULL) = (server_observed_at IS NULL))
) STRICT;

INSERT INTO reachability_exposure_next (id, kind, server_id, public, wanted_at, server_facts, server_observed_at, server_digest)
SELECT id, kind, server_id, public, wanted_at, server_facts, server_observed_at, server_digest FROM reachability_exposure;

DROP TABLE reachability_exposure;
ALTER TABLE reachability_exposure_next RENAME TO reachability_exposure;

CREATE UNIQUE INDEX reachability_exposure_server ON reachability_exposure (server_id) WHERE server_id IS NOT NULL;
CREATE UNIQUE INDEX reachability_exposure_ui ON reachability_exposure (kind) WHERE kind = 'ui-portal';
-- One forward per transport and public port on the relay.
CREATE UNIQUE INDEX reachability_exposure_port ON reachability_exposure (transport, public_port) WHERE relayed = 1 AND public_port IS NOT NULL;

-- Connection address family, sent in the Node's network intent.
ALTER TABLE reachability_node_setting ADD COLUMN link_family TEXT NOT NULL DEFAULT 'auto'
    CHECK (link_family IN ('auto', 'ipv6', 'ipv4'));
