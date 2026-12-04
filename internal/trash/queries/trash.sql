-- name: ListTrackings :many
SELECT * FROM trash_tracking ORDER BY id;

-- name: PutTracking :exec
INSERT INTO trash_tracking (id, app, kind, upstream, format_id, target_id, naming_type, naming_field, base, "commit", removed, pick)
VALUES (sqlc.arg(id), sqlc.arg(app), sqlc.arg(kind), sqlc.arg(upstream), sqlc.arg(format_id), sqlc.arg(target_id),
    sqlc.narg(naming_type), sqlc.narg(naming_field), sqlc.arg(base), sqlc.arg(commit), sqlc.arg(removed), sqlc.narg(pick))
ON CONFLICT (id) DO UPDATE SET upstream = excluded.upstream, base = excluded.base, "commit" = excluded."commit",
    removed = excluded.removed, pick = excluded.pick;

-- name: DeleteTracking :execrows
DELETE FROM trash_tracking WHERE id = sqlc.arg(id);

-- name: ListReviews :many
SELECT * FROM trash_review ORDER BY tracking_id, field;

-- name: ClearReviews :exec
DELETE FROM trash_review WHERE tracking_id = sqlc.arg(tracking_id);

-- name: PutReview :exec
INSERT INTO trash_review (tracking_id, field, theirs, "commit", conflict, reason)
VALUES (sqlc.arg(tracking_id), sqlc.arg(field), sqlc.narg(theirs), sqlc.arg(commit), sqlc.arg(conflict), sqlc.arg(reason));

-- name: GetState :one
SELECT * FROM trash_state WHERE id = 1;

-- name: PutCommit :exec
INSERT INTO trash_state (id, "commit", committed_at, announced) VALUES (1, sqlc.arg(commit), sqlc.arg(committed_at), '[]')
ON CONFLICT (id) DO UPDATE SET "commit" = excluded."commit", committed_at = excluded.committed_at;

-- name: GetSettings :one
SELECT * FROM trash_settings WHERE id = 1;

-- name: SetTake :exec
UPDATE trash_settings SET take = sqlc.narg(take) WHERE id = 1;

-- name: PutChecked :exec
UPDATE trash_state SET checked_at = sqlc.arg(checked_at), etag = sqlc.narg(etag), failure = NULL WHERE id = 1;

-- name: PutFailure :exec
UPDATE trash_state SET failure = sqlc.arg(failure) WHERE id = 1;

-- name: PutAnnounced :exec
UPDATE trash_state SET announced = sqlc.arg(announced) WHERE id = 1;
