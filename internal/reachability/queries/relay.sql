-- name: SetRelayed :execrows
UPDATE reachability_exposure SET relayed = sqlc.arg(relayed), ipv6_enough = CASE WHEN sqlc.arg(relayed) = 1 THEN 0 ELSE ipv6_enough END
WHERE id = sqlc.arg(id) AND kind != 'named-port';

-- name: InsertPort :exec
INSERT INTO reachability_exposure (id, kind, wanted_at, relayed, transport, public_port, target_node_id, local_addr)
VALUES (sqlc.arg(id), 'named-port', sqlc.arg(wanted_at), 1, sqlc.arg(transport), sqlc.arg(public_port), sqlc.arg(target_node_id), sqlc.arg(local_addr));

-- name: UpdatePort :execrows
UPDATE reachability_exposure SET transport = sqlc.arg(transport), public_port = sqlc.arg(public_port),
    target_node_id = sqlc.arg(target_node_id), local_addr = sqlc.arg(local_addr)
WHERE id = sqlc.arg(id) AND kind = 'named-port';

-- name: DeletePortsTo :exec
DELETE FROM reachability_exposure WHERE kind = 'named-port' AND target_node_id IN (sqlc.slice(ids));

-- name: SetLinkFamily :exec
INSERT INTO reachability_node_setting (node_id, link_family) VALUES (sqlc.arg(node_id), sqlc.arg(link_family))
ON CONFLICT (node_id) DO UPDATE SET link_family = excluded.link_family;

-- name: CountRelayed :one
SELECT COUNT(*) FROM reachability_exposure WHERE relayed = 1;
