-- name: ListMappings :many
SELECT * FROM netfacts_mapping ORDER BY family, addr, port, protocol;

-- name: AskMapping :one
INSERT INTO netfacts_mapping (family, addr, port, protocol, method, gateway, external_port, nonce, asked_at)
VALUES (@family, @addr, @port, 'tcp', @method, @gateway, @external_port, @nonce, @asked_at)
ON CONFLICT (family, addr, port, protocol) DO UPDATE SET
    method = excluded.method, gateway = excluded.gateway, external_port = excluded.external_port,
    nonce = excluded.nonce, asked_at = excluded.asked_at, granted_at = NULL, expires_at = NULL, refused = NULL,
    external_addr = NULL,
    unique_id = CASE WHEN excluded.method = 'igd2-pinhole' THEN netfacts_mapping.unique_id END,
    tries = CASE WHEN netfacts_mapping.retry_at IS NULL THEN 0 ELSE netfacts_mapping.tries END,
    retry_at = NULL
RETURNING *;

-- name: SettleMapping :exec
UPDATE netfacts_mapping SET granted_at = @granted_at, expires_at = @expires_at, external_addr = @external_addr,
    unique_id = @unique_id, refused = @refused, tries = @tries, retry_at = @retry_at
WHERE family = @family AND addr = @addr AND port = @port AND protocol = 'tcp';

-- name: DeleteMapping :exec
DELETE FROM netfacts_mapping WHERE family = @family AND addr = @addr AND port = @port AND protocol = 'tcp';
