-- name: GetServed :one
SELECT node_id, served_at FROM relaying_served WHERE id = 1;

-- name: SetServed :exec
UPDATE relaying_served SET node_id = sqlc.narg(node_id), served_at = sqlc.arg(served_at) WHERE id = 1;

-- name: AddTraffic :exec
INSERT INTO relaying_traffic (node_id, day, in_bytes, out_bytes)
VALUES (sqlc.arg(node_id), sqlc.arg(day), sqlc.arg(in_bytes), sqlc.arg(out_bytes))
ON CONFLICT (node_id, day) DO UPDATE SET
    in_bytes = in_bytes + excluded.in_bytes,
    out_bytes = out_bytes + excluded.out_bytes;

-- name: PruneTraffic :exec
DELETE FROM relaying_traffic WHERE day < sqlc.arg(oldest);

-- name: SumTraffic :one
SELECT CAST(COALESCE(SUM(in_bytes), 0) AS INTEGER) AS in_bytes, CAST(COALESCE(SUM(out_bytes), 0) AS INTEGER) AS out_bytes
FROM relaying_traffic WHERE node_id = sqlc.arg(node_id) AND day >= sqlc.arg(since);

-- name: CountRelayed :one
SELECT COUNT(*) FROM reachability_exposure WHERE relayed = 1;
