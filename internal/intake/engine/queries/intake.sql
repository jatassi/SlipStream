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

-- name: StartRun :execrows
UPDATE intake_run SET state = 'bringing-in', started_at = sqlc.arg(started_at)
WHERE id = sqlc.arg(id) AND state = 'ready';

-- name: EndRun :exec
UPDATE intake_run SET state = 'brought-in', ended_at = sqlc.arg(ended_at) WHERE id = sqlc.arg(id) AND state = 'bringing-in';

-- name: ListDue :many
SELECT * FROM intake_row
WHERE run_id = sqlc.arg(run_id) AND kind = sqlc.arg(kind) AND outcome = 'bring' AND target_id IS NULL
ORDER BY source_key
LIMIT sqlc.arg(lim);

-- name: SetTarget :exec
UPDATE intake_row SET target_id = sqlc.arg(target_id)
WHERE run_id = sqlc.arg(run_id) AND kind = sqlc.arg(kind) AND source_key = sqlc.arg(source_key);

-- name: SetFolder :exec
UPDATE intake_row SET folder = sqlc.narg(folder)
WHERE run_id = sqlc.arg(run_id) AND kind = sqlc.arg(kind) AND source_key = sqlc.arg(source_key);

-- name: StayRow :exec
UPDATE intake_row SET outcome = 'stay', reason = sqlc.arg(reason)
WHERE run_id = sqlc.arg(run_id) AND kind = sqlc.arg(kind) AND source_key = sqlc.arg(source_key) AND target_id IS NULL;

-- name: CountBrought :many
SELECT kind, count(*) AS total, count(target_id) AS done FROM intake_row
WHERE run_id = sqlc.arg(run_id) AND outcome = 'bring' GROUP BY kind ORDER BY kind;

-- name: SetSent :exec
UPDATE intake_row SET sent = sqlc.arg(sent)
WHERE run_id = sqlc.arg(run_id) AND kind = 'account' AND target_id = sqlc.arg(target_id);

-- name: ListUnsent :many
SELECT target_id FROM intake_row
WHERE run_id = sqlc.arg(run_id) AND kind = 'account' AND outcome = 'bring' AND target_id IS NOT NULL AND coalesce(sent, '') <> 'sent'
ORDER BY source_key;

-- name: CountSent :one
SELECT count(*) FROM intake_row
WHERE run_id = sqlc.arg(run_id) AND kind = 'account' AND sent = 'sent';

-- name: PutRoot :exec
INSERT INTO intake_root (root_id, from_at) VALUES (sqlc.arg(root_id), sqlc.arg(from_at))
ON CONFLICT (root_id) DO NOTHING;

-- name: ListRoots :many
SELECT * FROM intake_root ORDER BY root_id;

-- name: GetRoot :one
SELECT * FROM intake_root WHERE root_id = sqlc.arg(root_id);

-- name: SetCompared :exec
UPDATE intake_root SET compared_at = sqlc.arg(compared_at) WHERE root_id = sqlc.arg(root_id) AND compared_at IS NULL;

-- name: ListBroughtFolders :many
SELECT target_id, folder FROM intake_row
WHERE kind LIKE 'work:%' AND target_id IS NOT NULL AND folder IS NOT NULL
ORDER BY target_id;

-- name: IsBroughtWork :one
SELECT count(*) FROM intake_row WHERE kind LIKE 'work:%' AND target_id = sqlc.arg(target_id);

-- name: ListBroughtWorks :many
SELECT target_id FROM intake_row WHERE kind LIKE 'work:%' AND target_id IS NOT NULL ORDER BY target_id;

-- name: ListBroughtRequests :many
SELECT target_id FROM intake_row WHERE kind = 'request' AND target_id IN (sqlc.slice(ids)) ORDER BY target_id;

-- name: GetBringingIn :one
SELECT * FROM intake_run WHERE state = 'bringing-in';

-- name: AnyBroughtIn :one
SELECT count(*) FROM intake_run WHERE state = 'brought-in';
