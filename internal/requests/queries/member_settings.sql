-- name: SetEmailWhenReady :exec
INSERT INTO requests_member_settings (account_id, email_when_ready) VALUES (sqlc.arg(account_id), sqlc.arg(email_when_ready))
ON CONFLICT (account_id) DO UPDATE SET email_when_ready = excluded.email_when_ready;

-- name: ListEmailWhenReady :many
SELECT account_id, email_when_ready FROM requests_member_settings
WHERE account_id IN (sqlc.slice(account_ids))
ORDER BY account_id;
