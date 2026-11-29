-- name: MarkAvailable :execrows
UPDATE requests_request SET available_at = sqlc.arg(at)
WHERE id = sqlc.arg(id) AND available_at IS NULL AND decision = 'approved';

-- name: MarkDelayed :execrows
UPDATE requests_request SET delayed_at = sqlc.arg(at)
WHERE id = sqlc.arg(id) AND delayed_at IS NULL AND decision = 'approved';
