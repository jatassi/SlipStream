-- name: GetRequest :one
SELECT * FROM requests_request WHERE id = ?;

-- name: ListRequests :many
SELECT * FROM requests_request
WHERE NOT CAST(sqlc.arg(named) AS INTEGER) OR id IN (sqlc.slice(ids))
ORDER BY made_at, id;

-- name: ListPicksOf :many
SELECT * FROM requests_pick WHERE request_id IN (sqlc.slice(request_ids)) ORDER BY request_id, rowid;

-- name: ListWatchersOf :many
SELECT * FROM requests_watcher WHERE request_id IN (sqlc.slice(request_ids)) ORDER BY request_id, watched_at, account_id;

-- name: ListActiveByKey :many
SELECT sqlc.embed(r), p.level_key, p.item_key, p.label AS pick_label, p.parent_key, p.parent_label
FROM requests_request r
LEFT JOIN requests_pick p ON p.request_id = r.id
WHERE r.content_type = sqlc.arg(content_type) AND r.work_key = sqlc.arg(work_key)
    AND (r.decision = 'pending' OR r.decision = 'approved' AND r.available_at IS NULL AND r.work_id IS NOT NULL)
ORDER BY r.made_at, r.id, p.rowid;

-- name: CountAutoSince :one
SELECT count(*) FROM requests_request
WHERE account_id = sqlc.arg(account_id) AND content_type = sqlc.arg(content_type)
    AND approval = 'auto' AND passed_at IS NULL AND made_at >= sqlc.arg(since);

-- name: GetSettings :one
SELECT * FROM requests_settings WHERE id = 1;

-- name: GetMember :one
SELECT * FROM requests_member WHERE account_id = ?;

-- name: ListDefaultLimits :many
SELECT * FROM requests_default_limit ORDER BY content_type;
