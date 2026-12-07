-- name: InsertRequest :exec
INSERT INTO requests_request (id, content_type, work_key, work_id, label, poster_source, poster_path, account_id, note, future, made_at, decision)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'pending');

-- name: InsertPick :exec
INSERT INTO requests_pick (request_id, level_key, item_key, label, parent_key, parent_label)
VALUES (?, ?, ?, ?, ?, ?);

-- name: Block :exec
UPDATE requests_request SET blocked = ? WHERE id = ? AND decision = 'pending';

-- name: Pass :execrows
UPDATE requests_request SET account_id = sqlc.arg(to), passed_at = sqlc.arg(passed_at)
WHERE id = sqlc.arg(id) AND account_id IS sqlc.arg(from);

-- name: InsertWatcher :exec
INSERT INTO requests_watcher (request_id, account_id, watched_at) VALUES (?, ?, ?)
ON CONFLICT (request_id, account_id) DO NOTHING;

-- name: DeleteWatcher :execrows
DELETE FROM requests_watcher WHERE request_id = ? AND account_id = ?;

-- name: EarliestWatcher :one
SELECT account_id FROM requests_watcher WHERE request_id = ?
ORDER BY watched_at, account_id
LIMIT 1;

-- name: BringInRequest :exec
INSERT INTO requests_request (id, content_type, work_key, work_id, label, poster_source, poster_path, account_id, future, made_at,
    decision, approval, decided_by, decided_at, reason, available_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
