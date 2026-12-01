-- name: Settings :one
SELECT install, versions, wait_s FROM updates_settings WHERE id = 1;

-- name: SetSettings :exec
INSERT INTO updates_settings (id, install, versions, wait_s) VALUES (1, @install, @versions, @wait_s)
ON CONFLICT (id) DO UPDATE SET install = excluded.install, versions = excluded.versions, wait_s = excluded.wait_s;

-- name: SetHeld :exec
UPDATE updates_versions SET held_at = @at WHERE version = @version AND held_at IS NULL;

-- name: SetPulled :exec
UPDATE updates_versions SET pulled_at = @at WHERE version = @version AND pulled_at IS NULL;
