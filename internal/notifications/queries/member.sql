-- name: InsertMemberShown :exec
INSERT INTO notifications_member_shown (account_id, event_id, kind, at, shown_at)
VALUES (sqlc.arg(account_id), sqlc.arg(event_id), sqlc.arg(kind), sqlc.arg(at), sqlc.arg(shown_at))
ON CONFLICT (account_id, event_id) DO NOTHING;

-- name: ListMemberShown :many
SELECT * FROM notifications_member_shown
WHERE account_id = sqlc.arg(account_id) AND seq < sqlc.arg(before)
ORDER BY seq DESC
LIMIT sqlc.arg(limit);

-- name: CountMyUnread :one
SELECT count(*) FROM (
    SELECT 1 FROM notifications_member_shown
    WHERE account_id = sqlc.arg(account_id) AND seq > sqlc.arg(seq)
    ORDER BY seq
    LIMIT 100
);

-- name: GetMemberSeen :one
SELECT seq FROM notifications_member_seen WHERE account_id = sqlc.arg(account_id);

-- name: UpsertMemberSeen :exec
INSERT INTO notifications_member_seen (account_id, seq) VALUES (sqlc.arg(account_id), sqlc.arg(seq))
ON CONFLICT (account_id) DO UPDATE SET seq = max(seq, excluded.seq);
