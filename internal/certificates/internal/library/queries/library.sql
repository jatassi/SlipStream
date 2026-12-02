-- name: GetSettings :one
SELECT * FROM certificates_settings WHERE id = 1;

-- name: SetName :exec
UPDATE certificates_settings SET name = @name WHERE id = 1;

-- name: SetSource :exec
UPDATE certificates_settings
SET source = @source, directory = @directory, eab_key_id = @eab_key_id, eab_key_sealed = @eab_key_sealed,
    cert_file = @cert_file, key_file = @key_file
WHERE id = 1;

-- name: SetTerms :exec
UPDATE certificates_settings SET terms_directory = @terms_directory, terms_url = @terms_url WHERE id = 1;

-- name: SetTuning :exec
UPDATE certificates_settings SET renew_share = @renew_share, warn_within_seconds = @warn_within_seconds WHERE id = 1;
