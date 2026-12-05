-- name: InsertLevel :execrows
INSERT INTO requests_level (request_id, level, ready_at, notice_due_at) VALUES (?, ?, ?, ?)
ON CONFLICT DO NOTHING;

-- name: ListLevels :many
SELECT request_id, level, ready_at, notice_due_at FROM requests_level
WHERE request_id IN (sqlc.slice(ids)) ORDER BY request_id, ready_at, level;
