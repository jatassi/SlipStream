-- name: InsertRun :exec
INSERT INTO intake_run (id, source, node_id, path, state, created_by)
VALUES (sqlc.arg(id), sqlc.arg(source), sqlc.arg(node_id), sqlc.arg(path), 'reading', sqlc.arg(created_by));

-- name: GetOpenRun :one
SELECT * FROM intake_run WHERE state <> 'brought-in';

-- name: GetRun :one
SELECT * FROM intake_run WHERE id = sqlc.arg(id);

-- name: ListRunIDs :many
SELECT id, state FROM intake_run ORDER BY id;

-- name: DeleteRun :exec
DELETE FROM intake_run WHERE id = sqlc.arg(id);

-- name: MoveRun :execrows
UPDATE intake_run SET state = sqlc.arg(state), reason = sqlc.narg(reason)
WHERE id = sqlc.arg(id) AND state = sqlc.arg(from_state);

-- name: SetSnapshotAt :exec
UPDATE intake_run SET snapshot_at = sqlc.arg(snapshot_at) WHERE id = sqlc.arg(id);

-- name: SetMappings :exec
UPDATE intake_run SET mappings = sqlc.arg(mappings) WHERE id = sqlc.arg(id);

-- name: DeleteRows :exec
DELETE FROM intake_row WHERE run_id = sqlc.arg(run_id);

-- name: InsertRow :exec
INSERT INTO intake_row (run_id, kind, source_key, label, outcome, reason, folder)
VALUES (sqlc.arg(run_id), sqlc.arg(kind), sqlc.arg(source_key), sqlc.arg(label), sqlc.arg(outcome), sqlc.narg(reason), sqlc.narg(folder));

-- name: ListRows :many
SELECT * FROM intake_row WHERE run_id = sqlc.arg(run_id) ORDER BY kind, source_key;

-- name: PageRows :many
SELECT * FROM intake_row
WHERE run_id = sqlc.arg(run_id)
  AND (CAST(sqlc.arg(kind) AS TEXT) = '' OR kind = sqlc.arg(kind))
  AND (CAST(sqlc.arg(outcome) AS TEXT) = '' OR outcome = sqlc.arg(outcome))
  AND (kind, source_key) > (sqlc.arg(after_kind), sqlc.arg(after_source))
ORDER BY kind, source_key
LIMIT sqlc.arg(lim);

-- name: CountRows :many
SELECT kind, outcome, count(*) AS n FROM intake_row WHERE run_id = sqlc.arg(run_id) GROUP BY kind, outcome ORDER BY kind, outcome;

-- name: GetCurrentRun :one
SELECT * FROM intake_run ORDER BY state = 'brought-in', id LIMIT 1;
