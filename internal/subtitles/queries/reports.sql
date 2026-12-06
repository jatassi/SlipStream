-- name: GetReport :one
SELECT * FROM subtitles_report WHERE id = sqlc.arg(id);

-- name: GetOpenReport :one
SELECT * FROM subtitles_report
WHERE item_id = sqlc.arg(item_id) AND language = sqlc.arg(language) AND forced = sqlc.arg(forced) AND closed_at IS NULL;

-- name: InsertReport :exec
INSERT INTO subtitles_report (id, item_id, work_id, language, forced, again, opened_at)
VALUES (sqlc.arg(id), sqlc.arg(item_id), sqlc.arg(work_id), sqlc.arg(language), sqlc.arg(forced), sqlc.arg(again), sqlc.arg(opened_at));

-- name: InsertReportMember :exec
INSERT INTO subtitles_report_member (report_id, account_id, problem, note, filed_at, opened)
VALUES (sqlc.arg(report_id), sqlc.arg(account_id), sqlc.arg(problem), sqlc.narg(note), sqlc.arg(filed_at), sqlc.arg(opened));

-- name: InsertReportFile :exec
INSERT INTO subtitles_report_file (report_id, file_id, state, reason, replaced_at, earlier_attempt)
VALUES (sqlc.arg(report_id), sqlc.arg(file_id), sqlc.arg(state), sqlc.narg(reason), sqlc.narg(replaced_at), sqlc.narg(earlier_attempt));

-- name: CountOpenedSince :one
-- The reports an Account opened at or after since; joins don't count.
SELECT count(*) FROM subtitles_report_member
WHERE account_id = sqlc.arg(account_id) AND opened = 1 AND filed_at >= sqlc.arg(since);

-- name: LastFixed :one
SELECT closed_at FROM subtitles_report
WHERE item_id = sqlc.arg(item_id) AND language = sqlc.arg(language) AND forced = sqlc.arg(forced)
    AND closed = 'fixed' AND closed_at >= sqlc.arg(since)
ORDER BY closed_at DESC LIMIT 1;

-- name: ListOpenRowsOfKey :many
SELECT sqlc.embed(rf), r.language, r.forced FROM subtitles_report_file rf JOIN subtitles_report r ON r.id = rf.report_id
WHERE rf.file_id = sqlc.arg(file_id) AND r.language = sqlc.arg(language) AND r.forced = sqlc.arg(forced) AND r.closed_at IS NULL
ORDER BY rf.report_id;

-- name: ListOpenRowsOfFiles :many
SELECT sqlc.embed(rf), r.language, r.forced FROM subtitles_report_file rf JOIN subtitles_report r ON r.id = rf.report_id
WHERE rf.file_id IN (sqlc.slice(file_ids)) AND r.closed_at IS NULL
ORDER BY rf.file_id, rf.report_id;

-- name: ListReportRows :many
SELECT sqlc.embed(rf), r.language, r.forced FROM subtitles_report_file rf JOIN subtitles_report r ON r.id = rf.report_id
WHERE rf.report_id IN (sqlc.slice(report_ids))
ORDER BY rf.report_id, rf.file_id;

-- name: UpdateReportFile :exec
UPDATE subtitles_report_file SET state = sqlc.arg(state), reason = sqlc.narg(reason), replaced_at = sqlc.narg(replaced_at),
    earlier_attempt = sqlc.narg(earlier_attempt)
WHERE report_id = sqlc.arg(report_id) AND file_id = sqlc.arg(file_id);

-- name: CopyReportTried :exec
-- The reporters' Mark bad rows of a doomed file, for each language an open
-- report holds it in, go to its replacer. Runs before MoveReportFiles.
INSERT OR IGNORE INTO subtitles_tried (file_id, language, forced, candidate_key, provider, release, match, outcome, tried_at, reporter_id)
SELECT sqlc.arg(to_file), t.language, t.forced, t.candidate_key, t.provider, t.release, t.match, t.outcome, t.tried_at, t.reporter_id
FROM subtitles_tried t
WHERE t.file_id = sqlc.arg(from_file) AND t.outcome = 'marked_bad' AND t.reporter_id IS NOT NULL AND EXISTS (
    SELECT 1 FROM subtitles_report_file rf JOIN subtitles_report r ON r.id = rf.report_id
    WHERE rf.file_id = sqlc.arg(from_file) AND r.language = t.language AND r.forced = t.forced AND r.closed_at IS NULL);

-- name: MoveReportFiles :exec
-- A doomed file's open rows go to its replacer with no earlier attempt.
-- Where the replacer already has a row in the report, the worse state
-- stays (stuck, then searching, then fixed) with its reason.
-- DeleteReportFiles then drops the doomed file's rows.
INSERT INTO subtitles_report_file (report_id, file_id, state, reason, replaced_at, earlier_attempt)
SELECT rf.report_id, sqlc.arg(to_file), rf.state, rf.reason, rf.replaced_at, NULL
FROM subtitles_report_file rf JOIN subtitles_report r ON r.id = rf.report_id
WHERE rf.file_id = sqlc.arg(from_file) AND r.closed_at IS NULL
ON CONFLICT (report_id, file_id) DO UPDATE SET state = excluded.state, reason = excluded.reason, replaced_at = excluded.replaced_at, earlier_attempt = NULL
WHERE CASE excluded.state WHEN 'stuck' THEN 2 WHEN 'searching' THEN 1 ELSE 0 END
    > CASE subtitles_report_file.state WHEN 'stuck' THEN 2 WHEN 'searching' THEN 1 ELSE 0 END;

-- name: DeleteReportFiles :exec
DELETE FROM subtitles_report_file
WHERE file_id = sqlc.arg(file_id) AND report_id IN (SELECT r.id FROM subtitles_report r WHERE r.closed_at IS NULL);

-- name: ListEmptyOpen :many
SELECT r.id FROM subtitles_report r
WHERE r.closed_at IS NULL AND NOT EXISTS (SELECT 1 FROM subtitles_report_file rf WHERE rf.report_id = r.id)
ORDER BY r.id;

-- name: ListOpenOfWorks :many
SELECT r.id FROM subtitles_report r
WHERE r.work_id IN (sqlc.slice(work_ids)) AND r.closed_at IS NULL
ORDER BY r.id;

-- name: CloseReport :execrows
UPDATE subtitles_report SET closed_at = sqlc.arg(closed_at), closed = sqlc.arg(closed), closed_by = sqlc.narg(closed_by), note = sqlc.narg(note)
WHERE id = sqlc.arg(id) AND closed_at IS NULL;

-- name: SetNeedsYou :execrows
-- Recorded once per report: a report that leaves Needs you and returns
-- keeps its first time.
UPDATE subtitles_report SET needs_you_at = sqlc.arg(needs_you_at) WHERE id = sqlc.arg(id) AND needs_you_at IS NULL;

-- name: ListReportMembers :many
SELECT * FROM subtitles_report_member WHERE report_id IN (sqlc.slice(report_ids))
ORDER BY report_id, filed_at, account_id;

-- name: ReportCounts :one
-- The open reports in Needs you and the first one's Work; no row when
-- none is.
SELECT r.work_id, count(*) OVER () AS waiting FROM subtitles_report r
WHERE r.closed_at IS NULL AND EXISTS (SELECT 1 FROM subtitles_report_file rf WHERE rf.report_id = r.id AND rf.state = 'stuck')
ORDER BY r.work_id LIMIT 1;

-- name: ListReportsOfWork :many
-- The Work's open reports, a row per file each holds.
SELECT r.id, r.item_id, r.language, r.forced, r.again, r.opened_at, r.needs_you_at,
    rf.file_id, rf.state, rf.reason, rf.replaced_at
FROM subtitles_report r JOIN subtitles_report_file rf ON rf.report_id = r.id
WHERE r.work_id = sqlc.arg(work_id) AND r.closed_at IS NULL
ORDER BY r.opened_at, r.id, rf.file_id;

-- name: LibraryReported :many
-- The Works with an open report in Needs you.
SELECT DISTINCT r.work_id FROM subtitles_report r
WHERE r.closed_at IS NULL AND EXISTS (SELECT 1 FROM subtitles_report_file rf WHERE rf.report_id = r.id AND rf.state = 'stuck')
ORDER BY r.work_id;

-- name: ListMyReports :many
SELECT r.item_id, r.language, r.forced FROM subtitles_report r
JOIN subtitles_report_member m ON m.report_id = r.id
WHERE r.work_id = sqlc.arg(work_id) AND r.closed_at IS NULL AND m.account_id = sqlc.arg(account_id)
ORDER BY r.item_id, r.language, r.forced;

-- name: HeldIn :many
-- Wants of the files that an open report holds in a row that isn't fixed
-- and that have no Sidecar.
SELECT w.file_id, w.language, w.forced, w.priority FROM subtitles_want w
WHERE w.file_id IN (sqlc.slice(file_ids)) AND w.unmet = 1 AND EXISTS (
    SELECT 1 FROM subtitles_report_file rf JOIN subtitles_report r ON r.id = rf.report_id
    WHERE rf.file_id = w.file_id AND r.language = w.language AND r.forced = w.forced
        AND r.closed_at IS NULL AND rf.state <> 'fixed')
ORDER BY w.file_id, w.language, w.forced;

-- name: PaceHeld :exec
-- The pace step: held wants of the files gain report and are due now.
UPDATE subtitles_want SET priority = 'report', due_at = min(coalesce(due_at, sqlc.arg(now)), sqlc.arg(now))
WHERE subtitles_want.file_id IN (sqlc.slice(file_ids)) AND subtitles_want.priority IS NOT 'report' AND subtitles_want.unmet = 1 AND EXISTS (
    SELECT 1 FROM subtitles_report_file rf JOIN subtitles_report r ON r.id = rf.report_id
    WHERE rf.file_id = subtitles_want.file_id AND r.language = subtitles_want.language AND r.forced = subtitles_want.forced
        AND r.closed_at IS NULL AND rf.state <> 'fixed');

-- name: ReleaseUnheld :exec
-- The pace step: wants of the files no open report holds lose report.
UPDATE subtitles_want SET priority = NULL
WHERE subtitles_want.file_id IN (sqlc.slice(file_ids)) AND subtitles_want.priority = 'report' AND NOT (subtitles_want.unmet = 1 AND EXISTS (
    SELECT 1 FROM subtitles_report_file rf JOIN subtitles_report r ON r.id = rf.report_id
    WHERE rf.file_id = subtitles_want.file_id AND r.language = subtitles_want.language AND r.forced = subtitles_want.forced
        AND r.closed_at IS NULL AND rf.state <> 'fixed'));
