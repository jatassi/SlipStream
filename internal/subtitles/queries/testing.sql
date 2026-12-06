-- name: CountSearchWork :one
-- subtitlestest's idle check: subtitle searches due, queued or running, and
-- subtitle file writes and removals due.
SELECT
    (SELECT count(*) FROM subtitles_want w WHERE w.queued_at IS NOT NULL OR w.attempt_id IS NOT NULL OR (w.priority IS NOT NULL AND w.due_at <= sqlc.arg(now)))
    + (SELECT count(*) FROM subtitles_write)
    + (SELECT count(*) FROM subtitles_removal rm WHERE rm.next_at <= sqlc.arg(now)) AS busy;
