-- name: ListNodes :many
SELECT * FROM nodes_node WHERE removed_at IS NULL ORDER BY id;

-- name: GetNode :one
SELECT * FROM nodes_node WHERE id = sqlc.arg(id) AND removed_at IS NULL;

-- name: GetNodeByKey :one
SELECT * FROM nodes_node WHERE public_key = sqlc.arg(public_key);

-- name: NameTaken :one
SELECT EXISTS (SELECT 1 FROM nodes_node WHERE name = sqlc.arg(name) AND id <> sqlc.arg(id) AND removed_at IS NULL);

-- name: RenameNode :exec
UPDATE nodes_node SET name = sqlc.arg(name) WHERE id = sqlc.arg(id);

-- name: RemoveNode :exec
UPDATE nodes_node SET removed_at = sqlc.arg(removed_at), removed_key = public_key, public_key = NULL
WHERE id = sqlc.arg(id) AND removed_at IS NULL;

-- name: ListRemovedNodes :many
SELECT id, removed_key FROM nodes_node WHERE removed_at IS NOT NULL ORDER BY id;

-- name: ListNames :many
SELECT id, name, removed_at FROM nodes_node ORDER BY id;

-- name: InsertNode :exec
INSERT INTO nodes_node (id, public_key, name, paired_at)
VALUES (sqlc.arg(id), sqlc.arg(public_key), sqlc.arg(name), sqlc.arg(paired_at));

-- name: SetPairedAt :exec
UPDATE nodes_node SET paired_at = sqlc.arg(paired_at) WHERE id = sqlc.arg(id);

-- name: SetSeenAt :exec
UPDATE nodes_node SET seen_at = sqlc.arg(seen_at) WHERE id = sqlc.arg(id);

-- name: ListAddresses :many
SELECT * FROM nodes_address ORDER BY node_id, position;

-- name: NodeAddresses :many
SELECT address FROM nodes_address WHERE node_id = sqlc.arg(node_id) ORDER BY position;

-- name: DeleteAddresses :exec
DELETE FROM nodes_address WHERE node_id = sqlc.arg(node_id);

-- name: InsertAddress :exec
INSERT INTO nodes_address (node_id, position, address)
VALUES (sqlc.arg(node_id), sqlc.arg(position), sqlc.arg(address));

-- name: ListRoles :many
SELECT * FROM nodes_role ORDER BY node_id, role;

-- name: NodeRoles :many
SELECT role FROM nodes_role WHERE node_id = sqlc.arg(node_id) ORDER BY role;

-- name: InsertRole :exec
INSERT INTO nodes_role (node_id, role, assigned_at)
VALUES (sqlc.arg(node_id), sqlc.arg(role), sqlc.arg(assigned_at))
ON CONFLICT (node_id, role) DO NOTHING;

-- name: AssignRole :execrows
INSERT INTO nodes_role (node_id, role, assigned_at)
VALUES (sqlc.arg(node_id), sqlc.arg(role), sqlc.arg(assigned_at))
ON CONFLICT (node_id, role) DO NOTHING;

-- name: DeleteRole :exec
DELETE FROM nodes_role WHERE node_id = sqlc.arg(node_id) AND role = sqlc.arg(role);

-- name: InsertJoinCode :exec
INSERT INTO nodes_join_code (id, secret_hash, created_at, expires_at)
VALUES (sqlc.arg(id), sqlc.arg(secret_hash), sqlc.arg(created_at), sqlc.arg(expires_at));

-- name: GetJoinCode :one
SELECT * FROM nodes_join_code WHERE secret_hash = sqlc.arg(secret_hash);

-- name: GetJoinCodeByID :one
SELECT * FROM nodes_join_code WHERE id = sqlc.arg(id);

-- name: ListOpenJoinCodes :many
SELECT * FROM nodes_join_code
WHERE used_by IS NULL AND expires_at > sqlc.arg(now)
ORDER BY created_at, id;

-- name: UseJoinCode :exec
UPDATE nodes_join_code SET used_by = sqlc.arg(used_by), used_at = sqlc.arg(used_at), dial_address = NULL, dial_at = NULL
WHERE secret_hash = sqlc.arg(secret_hash);

-- name: SetJoinCodeDial :exec
UPDATE nodes_join_code SET dial_address = sqlc.arg(dial_address), dial_at = sqlc.arg(dial_at) WHERE id = sqlc.arg(id);

-- name: DeleteJoinCode :execrows
DELETE FROM nodes_join_code WHERE id = sqlc.arg(id);

-- name: DeleteJoinCodesExpiredBefore :exec
DELETE FROM nodes_join_code WHERE expires_at < sqlc.arg(expires_at);

-- name: GetJoinCodeLifetime :one
SELECT join_code_lifetime_seconds FROM nodes_settings WHERE id = 1;

-- name: SetJoinCodeLifetime :exec
UPDATE nodes_settings SET join_code_lifetime_seconds = sqlc.arg(join_code_lifetime_seconds) WHERE id = 1;

-- name: ListForfeits :many
SELECT node_id, role FROM nodes_forfeit ORDER BY node_id, role;

-- name: GetOfflineGrace :one
SELECT offline_grace_seconds FROM nodes_settings WHERE id = 1;

-- name: SetOfflineGrace :exec
UPDATE nodes_settings SET offline_grace_seconds = sqlc.arg(offline_grace_seconds) WHERE id = 1;

-- name: InsertForfeit :exec
INSERT INTO nodes_forfeit (node_id, role, declared_at)
VALUES (sqlc.arg(node_id), sqlc.arg(role), sqlc.arg(declared_at));

-- name: DeleteForfeit :exec
DELETE FROM nodes_forfeit WHERE node_id = sqlc.arg(node_id) AND role = sqlc.arg(role);

-- name: ListDials :many
SELECT * FROM nodes_dial ORDER BY node_id, position;

-- name: NodeDials :many
SELECT address FROM nodes_dial WHERE node_id = sqlc.arg(node_id) ORDER BY position;

-- name: DeleteDials :exec
DELETE FROM nodes_dial WHERE node_id = sqlc.arg(node_id);

-- name: InsertDial :exec
INSERT INTO nodes_dial (node_id, position, address)
VALUES (sqlc.arg(node_id), sqlc.arg(position), sqlc.arg(address));

-- name: InsertSuperseded :exec
INSERT INTO nodes_superseded (public_key, node_id, proof, superseded_at)
VALUES (sqlc.arg(public_key), sqlc.arg(node_id), sqlc.arg(proof), sqlc.arg(superseded_at));

-- name: ListUnpairedSuperseded :many
SELECT s.public_key, s.proof FROM nodes_superseded s
WHERE NOT EXISTS (SELECT 1 FROM nodes_node n WHERE n.public_key = s.public_key OR n.removed_key = s.public_key)
ORDER BY s.public_key;

-- name: IsSuperseded :one
SELECT EXISTS (SELECT 1 FROM nodes_superseded WHERE public_key = sqlc.arg(public_key));

-- name: SetNodeKey :exec
UPDATE nodes_node SET public_key = sqlc.arg(public_key) WHERE id = sqlc.arg(id) AND removed_at IS NULL;

-- name: GetFence :one
SELECT * FROM nodes_fence WHERE id = 1;

-- name: PutFence :exec
INSERT INTO nodes_fence (id, state, by_key, by_node, addresses, fenced_at)
VALUES (1, sqlc.arg(state), sqlc.arg(by_key), sqlc.arg(by_node), sqlc.arg(addresses), sqlc.arg(fenced_at))
ON CONFLICT (id) DO UPDATE SET state = excluded.state, by_key = excluded.by_key, by_node = excluded.by_node,
    addresses = excluded.addresses, fenced_at = excluded.fenced_at;

-- name: DeleteFence :exec
DELETE FROM nodes_fence WHERE id = 1;

-- name: ListRemovedSince :many
-- The keys of the Nodes removed at or after a time: a restore in place
-- removes them again from the library it restores.
SELECT removed_key FROM nodes_node WHERE removed_at >= sqlc.arg(since) ORDER BY removed_at, id;

-- name: GetGeneration :one
SELECT * FROM nodes_generation WHERE id = 1;

-- name: SetHandoverChanged :exec
UPDATE nodes_generation
SET generation = sqlc.arg(generation), handover_id = sqlc.arg(handover_id), handover_outcome = 'changed',
    announce_by = sqlc.arg(announce_by), announce_from = sqlc.arg(announce_from)
WHERE id = 1;

-- name: SetHandoverFailed :exec
UPDATE nodes_generation SET handover_id = sqlc.arg(handover_id), handover_outcome = 'failed' WHERE id = 1;

-- name: ClearAnnounce :exec
UPDATE nodes_generation SET announce_by = '', announce_from = NULL WHERE id = 1;

-- name: ListFollowing :many
SELECT * FROM nodes_following ORDER BY node_id;

-- name: InsertFollowing :exec
INSERT INTO nodes_following (node_id, redirector_id, generation)
VALUES (sqlc.arg(node_id), sqlc.arg(redirector_id), sqlc.arg(generation));

-- name: DeleteFollowing :one
DELETE FROM nodes_following WHERE node_id = sqlc.arg(node_id) RETURNING redirector_id;

-- name: DeleteFollowingOf :exec
DELETE FROM nodes_following WHERE node_id = sqlc.arg(node_id) OR redirector_id = sqlc.arg(node_id);

-- name: ListFollowingFor :many
SELECT node_id FROM nodes_following WHERE redirector_id = sqlc.arg(redirector_id) ORDER BY node_id;

-- name: DeleteUnusedJoinCodes :exec
DELETE FROM nodes_join_code WHERE used_by IS NULL;

-- name: GetTimeZone :one
SELECT time_zone FROM nodes_settings WHERE id = 1;

-- name: SetTimeZone :exec
UPDATE nodes_settings SET time_zone = sqlc.arg(time_zone) WHERE id = 1;
