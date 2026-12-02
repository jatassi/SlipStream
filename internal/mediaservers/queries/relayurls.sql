-- name: ListRelayURLs :many
SELECT url FROM mediaservers_relay_url WHERE server_id = sqlc.arg(server_id) ORDER BY url;

-- name: ClaimRelayURL :exec
INSERT INTO mediaservers_relay_url (server_id, url, added_at)
VALUES (sqlc.arg(server_id), sqlc.arg(url), sqlc.arg(at))
ON CONFLICT (server_id, url) DO NOTHING;

-- name: ForgetRelayURL :exec
DELETE FROM mediaservers_relay_url WHERE server_id = sqlc.arg(server_id) AND url = sqlc.arg(url);
