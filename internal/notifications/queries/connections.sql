-- name: ListAdminConnections :many
SELECT * FROM notifications_connection WHERE owner_id IS NULL ORDER BY name;

-- name: ListOwnedBy :many
SELECT * FROM notifications_connection WHERE owner_id IN (sqlc.slice(owners)) ORDER BY owner_id, name;

-- name: ListDueConnections :many
SELECT * FROM notifications_connection
WHERE id IN (SELECT connection_id FROM notifications_delivery WHERE state = 'due')
ORDER BY id;

-- name: GetConnection :one
SELECT * FROM notifications_connection WHERE id = sqlc.arg(id);

-- name: GetOwnedConnection :one
SELECT * FROM notifications_connection WHERE id = sqlc.arg(id) AND owner_id = sqlc.arg(owner_id);

-- name: GetBuiltinEmail :one
SELECT * FROM notifications_connection WHERE owner_id = sqlc.arg(owner_id) AND provider = 'email';

-- name: InsertConnection :exec
INSERT INTO notifications_connection (id, name, provider, is_on, on_at, events, warnings, posters, node_id, settings, secrets_sealed, revision, created_at, owner_id)
VALUES (sqlc.arg(id), sqlc.arg(name), sqlc.arg(provider), sqlc.arg(is_on), sqlc.arg(on_at), sqlc.arg(events), sqlc.arg(warnings), sqlc.arg(posters), sqlc.narg(node_id), sqlc.arg(settings), sqlc.narg(secrets_sealed), 1, sqlc.arg(created_at), sqlc.narg(owner_id));

-- name: InsertBuiltinEmail :exec
INSERT INTO notifications_connection (id, name, provider, is_on, on_at, events, warnings, posters, node_id, settings, secrets_sealed, revision, created_at, owner_id)
VALUES (sqlc.arg(id), 'Email', 'email', 1, sqlc.arg(on_at), sqlc.arg(events), 0, 0, NULL, '{}', NULL, 1, sqlc.arg(created_at), sqlc.arg(owner_id));

-- name: UpsertBuiltinEmail :exec
INSERT INTO notifications_connection (id, name, provider, is_on, on_at, events, warnings, posters, node_id, settings, secrets_sealed, revision, created_at, owner_id)
VALUES (sqlc.arg(id), 'Email', 'email', 1, sqlc.arg(on_at), sqlc.arg(events), 0, 0, NULL, '{}', NULL, 1, sqlc.arg(created_at), sqlc.arg(owner_id))
ON CONFLICT (owner_id) WHERE owner_id IS NOT NULL AND provider = 'email'
DO UPDATE SET events = excluded.events, revision = revision + 1;

-- name: UpdateConnection :exec
UPDATE notifications_connection
SET name = sqlc.arg(name), is_on = sqlc.arg(is_on), on_at = sqlc.arg(on_at), events = sqlc.arg(events),
    warnings = sqlc.arg(warnings), posters = sqlc.arg(posters), node_id = sqlc.narg(node_id),
    settings = sqlc.arg(settings), secrets_sealed = sqlc.narg(secrets_sealed), revision = revision + 1
WHERE id = sqlc.arg(id);

-- name: BumpRevision :exec
UPDATE notifications_connection SET revision = revision + 1 WHERE id = sqlc.arg(id);

-- name: DeleteConnection :exec
DELETE FROM notifications_connection WHERE id = sqlc.arg(id);

-- name: ListScriptsOn :many
SELECT * FROM notifications_connection WHERE node_id = sqlc.arg(node_id) ORDER BY name;

-- name: ListPausedOwned :many
SELECT sqlc.embed(c), l.reason FROM notifications_connection c
JOIN notifications_line l ON l.connection_id = c.id
WHERE c.owner_id IS NOT NULL AND l.state = 'paused' AND l.revision = c.revision
  AND json_extract(l.reason, '$.code') IN (SELECT value FROM json_each(CAST(sqlc.arg(codes) AS TEXT)))
ORDER BY c.id;

-- name: CountOwnedByName :one
SELECT count(*) FROM notifications_connection
WHERE coalesce(owner_id, x'') = coalesce(sqlc.narg(owner_id), x'') AND name = sqlc.arg(name) AND id <> sqlc.arg(id)
  AND (owner_id IS NULL OR provider <> 'email');
