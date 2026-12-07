-- name: Decide :exec
UPDATE requests_request
SET decision = sqlc.arg(decision), approval = sqlc.narg(approval), decided_by = sqlc.arg(decided_by),
    decided_at = sqlc.arg(decided_at), reason = sqlc.narg(reason), blocked = NULL,
    work_id = coalesce(sqlc.arg(work_id), work_id)
WHERE id = sqlc.arg(id) AND decision = 'pending';

-- name: DeletePicks :exec
DELETE FROM requests_pick
WHERE request_id = sqlc.arg(request_id)
    AND (level_key IN (sqlc.slice(level_keys)) OR item_key IN (sqlc.slice(item_keys)));

-- name: DeleteRequest :exec
DELETE FROM requests_request WHERE id = ?;

-- name: SetSettings :exec
UPDATE requests_settings
SET open = ?, delayed_after_seconds = ?, longest_gap_seconds = ?, searches_a_minute = ?, ready_wait_seconds = ?
WHERE id = 1;

-- name: UpsertMember :exec
INSERT INTO requests_member (account_id, auto_approve, limits) VALUES (?, ?, ?)
ON CONFLICT (account_id) DO UPDATE SET auto_approve = excluded.auto_approve, limits = excluded.limits;

-- name: SetDefaultLimit :exec
INSERT INTO requests_default_limit (content_type, weekly) VALUES (?, ?)
ON CONFLICT (content_type) DO UPDATE SET weekly = excluded.weekly;

-- name: ResetDefaultLimit :exec
DELETE FROM requests_default_limit WHERE content_type = ?;

-- name: SetOpen :exec
UPDATE requests_settings SET open = ? WHERE id = 1;

-- name: SetSearchesAMinute :exec
UPDATE requests_settings SET searches_a_minute = ? WHERE id = 1;
