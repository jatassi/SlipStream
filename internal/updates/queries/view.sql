-- name: ViewLatestRun :one
SELECT * FROM updates_runs ORDER BY ended_at DESC, id DESC LIMIT 1;
