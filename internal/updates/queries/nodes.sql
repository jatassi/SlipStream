-- name: NodeBuilt :exec
INSERT INTO updates_node_builds (node_id, version, os, arch, install_kind, seen_at)
VALUES (@node_id, @version, @os, @arch, @install_kind, @seen_at)
ON CONFLICT (node_id) DO UPDATE SET
  version = excluded.version,
  os = excluded.os,
  arch = excluded.arch,
  install_kind = excluded.install_kind,
  seen_at = excluded.seen_at;

-- name: NodeBuild :one
SELECT * FROM updates_node_builds WHERE node_id = @node_id;

-- name: NodeBuilds :many
SELECT * FROM updates_node_builds ORDER BY node_id;

-- name: SetNodeFailure :exec
INSERT INTO updates_node_failures (node_id, version, failure, at) VALUES (@node_id, @version, @failure, @at)
ON CONFLICT (node_id) DO UPDATE SET version = excluded.version, failure = excluded.failure, at = excluded.at;

-- name: NodeFailure :one
SELECT * FROM updates_node_failures WHERE node_id = @node_id;

-- name: NodeFailures :many
SELECT * FROM updates_node_failures ORDER BY node_id;

-- name: ClearNodeFailure :exec
DELETE FROM updates_node_failures WHERE node_id = @node_id;

-- name: ClearRetryingFailures :exec
DELETE FROM updates_node_failures WHERE failure IN ('no_space', 'download_failed', 'swap_failed');
