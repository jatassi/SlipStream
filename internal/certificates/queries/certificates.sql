-- name: GetState :one
SELECT * FROM certificates_state WHERE id = 1;

-- name: PutState :exec
INSERT INTO certificates_state (
    id, name, source_id, chain_pem, key_pem, not_before, not_after, cert_id,
    window_start, window_end, window_read_at, files_digest,
    attempt, cause, cause_host, cause_port, cause_record, retry_at, terms_url, failed_at
) VALUES (
    1, @name, @source_id, @chain_pem, @key_pem, @not_before, @not_after, @cert_id,
    @window_start, @window_end, @window_read_at, @files_digest,
    @attempt, @cause, @cause_host, @cause_port, @cause_record, @retry_at, @terms_url, @failed_at
)
ON CONFLICT (id) DO UPDATE SET
    name = excluded.name, source_id = excluded.source_id, chain_pem = excluded.chain_pem,
    key_pem = excluded.key_pem, not_before = excluded.not_before, not_after = excluded.not_after,
    cert_id = excluded.cert_id, window_start = excluded.window_start, window_end = excluded.window_end,
    window_read_at = excluded.window_read_at, files_digest = excluded.files_digest,
    attempt = excluded.attempt, cause = excluded.cause, cause_host = excluded.cause_host,
    cause_port = excluded.cause_port, cause_record = excluded.cause_record,
    retry_at = excluded.retry_at, terms_url = excluded.terms_url, failed_at = excluded.failed_at;

-- name: GetAccount :one
SELECT * FROM certificates_account WHERE directory = @directory;

-- name: AddAccount :exec
INSERT INTO certificates_account (directory, key_pem) VALUES (@directory, @key_pem)
ON CONFLICT (directory) DO NOTHING;

-- name: SetAccountURI :exec
UPDATE certificates_account SET uri = @uri WHERE directory = @directory;

-- name: DeleteState :exec
DELETE FROM certificates_state;

-- name: DeleteAccounts :exec
DELETE FROM certificates_account;
