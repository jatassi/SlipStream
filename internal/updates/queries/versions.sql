-- name: InsertVersion :execrows
INSERT INTO updates_versions (version, channel, published_at, notes, key_id, found_at)
VALUES (@version, @channel, @published_at, @notes, @key_id, @found_at)
ON CONFLICT (version) DO NOTHING;

-- name: Versions :many
SELECT * FROM updates_versions ORDER BY version;

-- name: Untold :many
SELECT version, channel, published_at FROM updates_versions WHERE told_at IS NULL ORDER BY version;

-- name: SetTold :exec
UPDATE updates_versions SET told_at = @at WHERE version = @version;

-- name: VersionsChosen :one
SELECT versions FROM updates_settings WHERE id = 1;

-- name: Refused :many
SELECT * FROM updates_refused ORDER BY version;

-- name: Refuse :exec
INSERT INTO updates_refused (version, fault, at) VALUES (@version, @fault, @at)
ON CONFLICT (version) DO UPDATE SET fault = excluded.fault, at = excluded.at;

-- name: Admitted :exec
DELETE FROM updates_refused WHERE version = @version;
