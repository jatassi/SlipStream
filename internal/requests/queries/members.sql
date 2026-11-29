-- name: RedeemMember :exec
INSERT INTO requests_member (account_id, auto_approve, limits) VALUES (?, ?, ?)
ON CONFLICT (account_id) DO UPDATE SET auto_approve = excluded.auto_approve, limits = excluded.limits;
