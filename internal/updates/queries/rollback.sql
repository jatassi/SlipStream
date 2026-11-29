-- name: NewestRun :one
SELECT id, outcome FROM updates_runs ORDER BY ended_at DESC, id DESC LIMIT 1;

-- name: DockerNodes :many
SELECT node_id FROM updates_node_builds WHERE install_kind = 'docker' ORDER BY node_id;
