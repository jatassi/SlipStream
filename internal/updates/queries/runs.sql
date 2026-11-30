-- name: InsertRun :execrows
INSERT INTO updates_runs (id, from_version, to_version, cause, started_at, ended_at, outcome, reason, timed_out, backup, space_folder, space_short, announced_at)
VALUES (@id, @from_version, @to_version, @cause, @started_at, @ended_at, @outcome, @reason, @timed_out, @backup, @space_folder, @space_short, @announced_at)
ON CONFLICT (id) DO NOTHING;

-- name: SkipVersion :exec
UPDATE updates_versions SET skipped_at = @at WHERE version = @version AND skipped_at IS NULL;

-- name: ClearSkip :exec
UPDATE updates_versions SET skipped_at = NULL WHERE version = @version;

-- name: Unannounced :many
SELECT * FROM updates_runs WHERE announced_at IS NULL ORDER BY ended_at, id;

-- name: AnnouncedLike :one
SELECT count(*) FROM updates_runs
WHERE announced_at IS NOT NULL AND to_version = @to_version AND reason = @reason AND outcome = 'rolled_back';

-- name: SetAnnounced :exec
UPDATE updates_runs SET announced_at = @at WHERE id = @id;
