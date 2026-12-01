-- name: State :one
SELECT * FROM updates_state WHERE id = 1;

-- name: CheckPassed :exec
INSERT INTO updates_state (id, etag, last_ok_at) VALUES (1, @etag, @at)
ON CONFLICT (id) DO UPDATE SET
  etag = excluded.etag,
  last_ok_at = excluded.last_ok_at,
  failing_since = NULL,
  failures = 0,
  limited_until = NULL;

-- name: CheckFailed :exec
INSERT INTO updates_state (id, failing_since, failures, limited_until) VALUES (1, @at, 1, @limited_until)
ON CONFLICT (id) DO UPDATE SET
  failing_since = coalesce(updates_state.failing_since, excluded.failing_since),
  failures = updates_state.failures + 1,
  limited_until = excluded.limited_until;

-- name: SetSpace :exec
INSERT INTO updates_state (id, space_version, space_short, space_folder, space_at) VALUES (1, @version, @short, @folder, @at)
ON CONFLICT (id) DO UPDATE SET
  space_version = excluded.space_version,
  space_short = excluded.space_short,
  space_folder = excluded.space_folder,
  space_at = excluded.space_at;

-- name: ClearSpace :exec
UPDATE updates_state SET space_version = NULL, space_short = NULL, space_folder = NULL, space_at = NULL WHERE id = 1;
