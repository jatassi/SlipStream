-- mstest sets up with these a state the Controller reaches through steps
-- a test doesn't drive.

-- name: MarkShownScanned :exec
UPDATE mediaservers_mapping SET scanned_at = sqlc.arg(at) WHERE shown = 1;

-- name: InsertPlayedServer :exec
-- A server only its plays need, reached by the first Node.
INSERT INTO mediaservers_server (
    id, kind, name, address, identity, version, monitor_delay_ms, reaching_node_id, device_id, secrets_sealed,
    created_at, updated_at
) VALUES (
    sqlc.arg(id), sqlc.arg(kind), sqlc.arg(name), 'http://' || sqlc.arg(name) || '.invalid', sqlc.arg(name), '',
    CASE WHEN sqlc.arg(kind) = 'plex' THEN NULL ELSE 0 END, (SELECT n.id FROM nodes_node n ORDER BY n.id LIMIT 1),
    CASE WHEN sqlc.arg(kind) = 'plex' THEN NULL ELSE sqlc.arg(name) END, X'00', sqlc.arg(at), sqlc.arg(at)
);
