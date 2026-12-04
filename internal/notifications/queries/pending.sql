-- name: InsertPending :exec
INSERT INTO notifications_pending (event_id, kind, at, due_at, items, fold)
VALUES (sqlc.arg(event_id), sqlc.arg(kind), sqlc.arg(at), sqlc.arg(due_at), sqlc.narg(items), sqlc.narg(fold));

-- name: TakeFolded :one
DELETE FROM notifications_pending WHERE fold = sqlc.arg(fold) RETURNING due_at;

-- name: InsertPendingReader :exec
INSERT INTO notifications_pending_reader (event_id, account_id) VALUES (sqlc.arg(event_id), sqlc.arg(account_id));

-- name: ListPendingReaders :many
SELECT event_id, account_id FROM notifications_pending_reader
WHERE event_id IN (sqlc.slice(ids))
ORDER BY event_id, account_id;

-- name: ListDuePending :many
SELECT * FROM notifications_pending
WHERE due_at <= sqlc.arg(now)
ORDER BY due_at, event_id
LIMIT sqlc.arg(limit);

-- name: NextPending :one
SELECT due_at FROM notifications_pending ORDER BY due_at LIMIT 1;

-- name: DeletePending :exec
DELETE FROM notifications_pending WHERE event_id = sqlc.arg(event_id);

-- name: WaitingRaise :one
-- A Health key holds only URL-unreserved characters and ".", so its
-- quoted form is the same in Go's JSON and SQLite's, and matches one
-- element exactly.
SELECT event_id, items FROM notifications_pending
WHERE kind = 'new_health_item' AND instr(items, json_quote(CAST(sqlc.arg(key) AS TEXT))) > 0
ORDER BY event_id DESC
LIMIT 1;

-- name: SetPendingItems :exec
UPDATE notifications_pending SET items = sqlc.narg(items) WHERE event_id = sqlc.arg(event_id);

-- name: ListOwed :many
-- A pending row, a due delivery, or the newer entry a pending or due
-- message renders a key from.
SELECT p.event_id AS id FROM notifications_pending p WHERE p.event_id IN (sqlc.slice(ids))
UNION
SELECT d.event_id FROM notifications_delivery d WHERE d.state = 'due' AND d.event_id IN (sqlc.slice(due_ids))
UNION
SELECT w.worse_id FROM notifications_worse w
WHERE w.worse_id IN (sqlc.slice(worse_ids))
  AND (w.event_id IN (SELECT q.event_id FROM notifications_pending q)
       OR w.event_id IN (SELECT r.event_id FROM notifications_delivery r WHERE r.state = 'due'))
ORDER BY 1;

-- name: DeletePendingBefore :exec
-- A restore drops what the Backup held as not yet released from before it
-- was taken: the old Controller most likely released it already.
DELETE FROM notifications_pending WHERE at < sqlc.arg(before);
