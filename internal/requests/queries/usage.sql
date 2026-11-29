-- name: ApprovedPicksOfWork :many
SELECT r.id, p.level_key, p.item_key
FROM requests_request r
LEFT JOIN requests_pick p ON p.request_id = r.id
WHERE r.work_id = sqlc.arg(work_id) AND r.decision = 'approved' AND r.available_at IS NULL
ORDER BY r.id, p.rowid;

-- name: UsageSince :many
SELECT account_id, content_type, count(*) AS used
FROM requests_request
WHERE account_id IS NOT NULL AND approval = 'auto' AND passed_at IS NULL AND made_at >= sqlc.arg(since)
GROUP BY account_id, content_type
ORDER BY account_id, content_type;
