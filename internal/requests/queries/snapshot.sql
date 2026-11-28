-- name: ListActiveOfWorks :many
SELECT * FROM requests_request
WHERE work_id IN (sqlc.slice(work_ids))
    AND (decision = 'pending' OR decision = 'approved' AND available_at IS NULL)
ORDER BY made_at, id;

-- name: ListOrphans :many
SELECT * FROM requests_request WHERE account_id IS NULL ORDER BY made_at, id;
