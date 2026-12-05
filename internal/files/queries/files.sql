-- name: InsertFile :exec
INSERT INTO files_file (id, work_id, cut, root_id, path, size, probe, grab_id, quality, label, extra,
    release_name, title_read, modified_at, node_file_id, node_volume_id, probed_at, source_name,
    derived, derived_from_file_id, derived_target_id, conversion_version, steps_target_id, steps_version, steps_did)
VALUES (sqlc.arg(id), sqlc.arg(work_id), sqlc.arg(cut), sqlc.arg(root_id), sqlc.arg(path),
    sqlc.arg(size), sqlc.arg(probe), sqlc.arg(grab_id), sqlc.arg(quality), sqlc.arg(label), sqlc.arg(extra),
    sqlc.arg(release_name), sqlc.arg(title_read), sqlc.arg(modified_at), sqlc.arg(node_file_id), sqlc.arg(node_volume_id),
    sqlc.arg(probed_at), sqlc.narg(source_name),
    sqlc.arg(derived), sqlc.arg(derived_from_file_id), sqlc.arg(derived_target_id), sqlc.narg(conversion_version),
    sqlc.arg(steps_target_id), sqlc.narg(steps_version), sqlc.narg(steps_did));

-- name: RepointDerived :exec
UPDATE files_file SET derived_from_file_id = sqlc.arg(to_file) WHERE derived_from_file_id = sqlc.arg(from_file);

-- name: InsertFileItem :exec
INSERT INTO files_file_item (file_id, item_id, position) VALUES (sqlc.arg(file_id), sqlc.arg(item_id), sqlc.arg(position));

-- name: ListFileItemsOfWorks :many
SELECT i.file_id, i.item_id FROM files_file_item i JOIN files_file f ON f.id = i.file_id
WHERE f.work_id IN (sqlc.slice(work_ids)) ORDER BY i.file_id, i.position;

-- name: ListEveryFileItem :many
SELECT file_id, item_id FROM files_file_item ORDER BY file_id, position;

-- name: ListItemsOfFiles :many
SELECT file_id, item_id FROM files_file_item WHERE file_id IN (sqlc.slice(file_ids)) ORDER BY file_id, position;

-- name: InsertImported :exec
INSERT INTO files_imported (id, file_id, import_id, grab_id, work_id, placed_by, items, cells, replaced, quality, at)
VALUES (sqlc.arg(id), sqlc.arg(file_id), sqlc.narg(import_id), sqlc.narg(grab_id), sqlc.arg(work_id), sqlc.arg(placed_by),
    sqlc.arg(items), sqlc.arg(cells), sqlc.arg(replaced), sqlc.arg(quality), sqlc.arg(at));

-- name: ListPlacedByOfFiles :many
SELECT id, placed_by FROM files_file WHERE id IN (sqlc.slice(file_ids)) AND placed_by IS NOT NULL ORDER BY id;

-- name: SetPlacedBy :exec
UPDATE files_file SET placed_by = sqlc.arg(placed_by) WHERE id = sqlc.arg(id);

-- name: UpdateScanned :exec
UPDATE files_file SET path = sqlc.arg(path), size = sqlc.arg(size), probe = sqlc.arg(probe), grab_id = sqlc.arg(grab_id),
    quality = sqlc.arg(quality), release_name = sqlc.arg(release_name), title_read = sqlc.arg(title_read), modified_at = sqlc.arg(modified_at), node_file_id = sqlc.arg(node_file_id),
    node_volume_id = sqlc.arg(node_volume_id), gone_at = sqlc.arg(gone_at), probed_at = sqlc.arg(probed_at),
    probe_error = sqlc.arg(probe_error)
WHERE id = sqlc.arg(id);

-- name: RenameFile :exec
UPDATE files_file SET path = sqlc.arg(path), label = sqlc.arg(label), extra = sqlc.arg(extra) WHERE id = sqlc.arg(id);

-- name: DeleteFile :exec
DELETE FROM files_file WHERE id = sqlc.arg(id);

-- name: ListFilesOfWorks :many
SELECT * FROM files_file WHERE work_id IN (sqlc.slice(work_ids)) ORDER BY id;

-- name: ListFileReadsOfWorks :many
SELECT id, work_id, release_name, CAST(title_read AS TEXT) AS title_json FROM files_file WHERE work_id IN (sqlc.slice(work_ids)) ORDER BY work_id;

-- name: ListFileNamesOfWorks :many
SELECT id, work_id, release_name FROM files_file WHERE work_id IN (sqlc.slice(work_ids)) ORDER BY work_id;

-- name: ListEveryFile :many
SELECT * FROM files_file ORDER BY rowid;

-- name: ListBriefFilesOfWorks :many
SELECT id, work_id, cut, root_id, size, quality, extra, gone_at, derived, derived_from_file_id, derived_target_id, conversion_version FROM files_file WHERE work_id IN (sqlc.slice(work_ids)) ORDER BY work_id;

-- name: ListEveryBriefFile :many
SELECT id, work_id, cut, root_id, size, quality, extra, gone_at, derived, derived_from_file_id, derived_target_id, conversion_version FROM files_file ORDER BY rowid;

-- name: ListUnreadFiles :many
SELECT id, work_id, grab_id, path FROM files_file WHERE title_read IS NULL ORDER BY id;

-- name: SetFileRead :exec
UPDATE files_file SET release_name = sqlc.arg(release_name), title_read = sqlc.arg(title_read),
    source_name = CASE WHEN grab_id IS NULL THEN sqlc.arg(release_name) END
WHERE id = sqlc.arg(id) AND title_read IS NULL;

-- name: ListFileIDs :many
SELECT id FROM files_file ORDER BY id;

-- name: InsertFill :exec
INSERT INTO files_fill (file_id, target_id, item_id, edition, score, forced_at, forced_import_id)
VALUES (sqlc.arg(file_id), sqlc.arg(target_id), sqlc.arg(item_id), sqlc.arg(edition), sqlc.arg(score), sqlc.arg(forced_at), sqlc.arg(forced_import_id));

-- name: DeleteFill :exec
DELETE FROM files_fill WHERE item_id = sqlc.arg(item_id) AND edition = sqlc.arg(edition) AND target_id = sqlc.arg(target_id);

-- name: DeleteFillsOfTargets :exec
DELETE FROM files_fill WHERE target_id IN (sqlc.slice(target_ids));

-- name: ListFillsOfWorks :many
SELECT files_fill.* FROM files_fill
JOIN files_file ON files_file.id = files_fill.file_id
WHERE files_file.work_id IN (sqlc.slice(work_ids))
ORDER BY files_fill.item_id, files_fill.edition, files_fill.target_id;

-- name: ListEveryFill :many
SELECT * FROM files_fill ORDER BY rowid;

-- name: ListFillsOfTargets :many
SELECT files_fill.target_id, files_fill.file_id, files_file.work_id, files_fill.item_id, files_file.size FROM files_fill
JOIN files_file ON files_file.id = files_fill.file_id
WHERE files_fill.target_id IN (sqlc.slice(target_ids))
ORDER BY files_fill.target_id, files_fill.file_id;

-- name: GetMove :one
SELECT * FROM files_move WHERE file_id = sqlc.arg(file_id);

-- name: InsertMove :exec
INSERT INTO files_move (file_id, sits, origin) VALUES (sqlc.arg(file_id), sqlc.arg(sits), sqlc.arg(sits));

-- name: SetRing :execrows
UPDATE files_move SET ring = sqlc.arg(ring) WHERE file_id = sqlc.arg(file_id) AND sits = sqlc.arg(sits) AND ring IS NULL;

-- name: SetPath :exec
UPDATE files_file SET path = sqlc.arg(path) WHERE id = sqlc.arg(id);

-- name: PathSettled :one
SELECT EXISTS (SELECT 1 FROM files_file f WHERE f.root_id = sqlc.arg(root_id) AND f.path = sqlc.arg(path)
    AND NOT EXISTS (SELECT 1 FROM files_move m WHERE m.file_id = f.id));

-- name: MoveReached :execrows
UPDATE files_move SET sits = sqlc.arg(reached) WHERE file_id = sqlc.arg(file_id) AND sits = sqlc.arg(sits);

-- name: DeleteFileMove :exec
DELETE FROM files_move WHERE file_id = sqlc.arg(file_id);

-- name: DeleteMove :execrows
DELETE FROM files_move WHERE file_id = sqlc.arg(file_id) AND sits = sqlc.arg(sits);

-- name: FinishMove :execrows
DELETE FROM files_move WHERE file_id = sqlc.arg(file_id) AND sits = sqlc.arg(sits)
    AND EXISTS (SELECT 1 FROM files_file WHERE files_file.id = files_move.file_id AND files_file.path = sqlc.arg(path));

-- name: ListMoves :many
SELECT files_move.file_id, files_move.sits, files_move.origin, files_move.ring, files_file.work_id, files_file.root_id, files_file.path
FROM files_move JOIN files_file ON files_file.id = files_move.file_id
ORDER BY files_move.file_id;

-- name: InsertPrune :exec
INSERT INTO files_prune (root_id, folder) VALUES (sqlc.arg(root_id), sqlc.arg(folder)) ON CONFLICT DO NOTHING;

-- name: ListPrune :many
SELECT * FROM files_prune ORDER BY root_id, folder;

-- name: DeletePrune :exec
DELETE FROM files_prune WHERE root_id = sqlc.arg(root_id) AND folder = sqlc.arg(folder);

-- name: ListMovingFiles :many
SELECT file_id FROM files_move ORDER BY file_id;

-- name: ListMovingFilesOfWorks :many
SELECT m.file_id FROM files_move m JOIN files_file f ON f.id = m.file_id WHERE f.work_id IN (sqlc.slice(work_ids)) ORDER BY m.file_id;

-- name: CountMovingOfWork :one
SELECT count(*) FROM files_move m JOIN files_file f ON f.id = m.file_id WHERE f.work_id = sqlc.arg(work_id);

-- name: CountMovingByWork :many
SELECT f.work_id, count(*) AS files FROM files_move m JOIN files_file f ON f.id = m.file_id GROUP BY f.work_id ORDER BY f.work_id;

-- name: InsertDoomed :exec
INSERT INTO files_doomed (file_id, root_id, path, sits, origin)
VALUES (sqlc.arg(file_id), sqlc.arg(root_id), sqlc.arg(path), sqlc.arg(sits), sqlc.arg(origin));

-- name: SetReplacedBy :exec
UPDATE files_doomed SET replaced_by = sqlc.arg(replaced_by) WHERE file_id = sqlc.arg(file_id);

-- name: ListReplacers :many
-- Each doomed file an upgrade replaced, with the path its replacer
-- belongs at.
SELECT d.file_id, f.path FROM files_doomed d JOIN files_file f ON f.id = d.replaced_by ORDER BY d.file_id;

-- name: AwaitsRemoval :one
-- Whether a doomed file names file_id as its replacer and its removal
-- will name a path outside holding.
SELECT EXISTS (SELECT 1 FROM files_doomed d WHERE d.replaced_by = sqlc.arg(file_id)
    AND substr(coalesce(d.origin, d.path), 1, length(sqlc.arg(holding))) <> sqlc.arg(holding));

-- name: ListDoomed :many
SELECT * FROM files_doomed ORDER BY file_id;

-- name: DeleteDoomed :exec
DELETE FROM files_doomed WHERE file_id = sqlc.arg(file_id);

-- name: ListWorksOfCuts :many
SELECT DISTINCT work_id FROM files_file WHERE cut IN (sqlc.slice(cuts)) ORDER BY work_id;

-- name: CountFilesOfCut :one
SELECT count(*) FROM files_file WHERE cut = sqlc.arg(cut);

-- name: HasFiles :one
SELECT EXISTS (SELECT 1 FROM files_file WHERE work_id = sqlc.arg(work_id) AND gone_at IS NULL);

-- name: UseOfRoots :many
SELECT root_id, count(*) AS files, CAST(total(size) AS INTEGER) AS bytes FROM files_file
WHERE root_id IN (sqlc.slice(root_ids)) AND gone_at IS NULL GROUP BY root_id ORDER BY root_id;

-- name: DoomedOfRoots :many
SELECT root_id, count(*) AS files FROM files_doomed
WHERE root_id IN (sqlc.slice(root_ids)) GROUP BY root_id ORDER BY root_id;

-- name: ProofOfRoot :many
SELECT CAST(coalesce(m.sits, f.path) AS TEXT) AS path
FROM files_file f LEFT JOIN files_move m ON m.file_id = f.id
WHERE f.root_id = sqlc.arg(root_id) AND f.gone_at IS NULL ORDER BY f.id LIMIT 3;

-- name: RecordedOfRoot :many
SELECT f.id, f.path, m.sits, m.ring, f.size
FROM files_file f LEFT JOIN files_move m ON m.file_id = f.id
WHERE f.root_id = sqlc.arg(root_id) AND f.gone_at IS NULL ORDER BY f.id;

-- name: ScannedOfRoot :many
SELECT f.id, f.work_id, f.path, m.sits, m.ring, f.size, f.modified_at, f.node_file_id, f.node_volume_id, f.gone_at, f.probe_version
FROM files_file f LEFT JOIN files_move m ON m.file_id = f.id
WHERE f.root_id = sqlc.arg(root_id) ORDER BY f.id;

-- name: HeldOfRoot :many
SELECT CAST(m.sits AS TEXT) AS path FROM files_move m JOIN files_file f ON f.id = m.file_id WHERE f.root_id = sqlc.arg(root_id)
UNION SELECT d.path FROM files_doomed d WHERE d.root_id = sqlc.arg(root_id)
UNION SELECT CAST(e.sits AS TEXT) FROM files_doomed e WHERE e.root_id = sqlc.arg(root_id) AND e.sits IS NOT NULL
ORDER BY 1;

-- name: PathTaken :one
SELECT EXISTS (
    SELECT 1 FROM files_file a WHERE a.root_id = sqlc.arg(root_id) AND a.path = sqlc.arg(path)
    UNION ALL SELECT 1 FROM files_move m WHERE m.sits = sqlc.arg(path) AND EXISTS (SELECT 1 FROM files_file f WHERE f.id = m.file_id AND f.root_id = sqlc.arg(root_id))
    UNION ALL SELECT 1 FROM files_doomed d WHERE d.root_id = sqlc.arg(root_id) AND (d.path = sqlc.arg(path) OR d.sits = sqlc.arg(path)));

-- name: ListGone :many
SELECT root_id, path FROM files_file WHERE gone_at IS NOT NULL ORDER BY root_id, gone_at, id;

-- name: ListUnreadable :many
SELECT root_id, path, CAST(probe_error AS TEXT) AS line FROM files_file
WHERE probe_error IS NOT NULL AND gone_at IS NULL ORDER BY root_id, id;

-- name: CountGoneOfWorks :many
SELECT work_id, count(*) AS files FROM files_file WHERE gone_at IS NOT NULL AND work_id IN (sqlc.slice(work_ids)) GROUP BY work_id ORDER BY work_id;

-- name: CountEveryGone :many
SELECT work_id, count(*) AS files FROM files_file WHERE gone_at IS NOT NULL GROUP BY work_id ORDER BY work_id;

-- name: ListLeftIn :many
SELECT f.* FROM files_file f
WHERE f.work_id IN (sqlc.slice(work_ids)) AND f.gone_at IS NULL AND NOT EXISTS (SELECT 1 FROM files_move m WHERE m.file_id = f.id)
ORDER BY f.id;

-- name: ListFilesByID :many
SELECT * FROM files_file WHERE id IN (sqlc.slice(ids)) ORDER BY id;

-- name: ForgetGoneOfRoot :exec
DELETE FROM files_file WHERE root_id = sqlc.arg(root_id) AND gone_at IS NOT NULL;

-- name: ForgetGoneOfWork :exec
DELETE FROM files_file WHERE work_id = sqlc.arg(work_id) AND gone_at IS NOT NULL;

-- name: ListTracked :many
SELECT f.work_id, f.root_id, f.path, m.sits FROM files_file f LEFT JOIN files_move m ON m.file_id = f.id
WHERE f.gone_at IS NULL ORDER BY f.id;

-- name: ForgetGoneAt :exec
DELETE FROM files_file WHERE root_id = sqlc.arg(root_id) AND path = sqlc.arg(path) AND gone_at IS NOT NULL;

-- name: ListPaths :many
SELECT path FROM files_file ORDER BY id;

-- name: IDsAt :many
-- Each file of a root, gone ones included, whose bytes sit at one of
-- paths: at its move's place while one is pending, else at its path.
SELECT f.id, coalesce(m.sits, f.path) AS place FROM files_file f LEFT JOIN files_move m ON m.file_id = f.id
WHERE f.root_id = sqlc.arg(root_id) AND (m.sits IN (sqlc.slice(sits)) OR m.file_id IS NULL AND f.path IN (sqlc.slice(paths)))
ORDER BY f.id;

-- name: ListPutBack :many
-- Each live file that sits in its root's holding folder with no move
-- queued: a fresh import the disk queue put back.
SELECT f.id, f.work_id, f.root_id, f.path FROM files_file f
WHERE f.gone_at IS NULL AND substr(f.path, 1, length(sqlc.arg(holding))) = sqlc.arg(holding)
  AND NOT EXISTS (SELECT 1 FROM files_move m WHERE m.file_id = f.id)
ORDER BY f.root_id, f.id;

-- name: ListLandingsOfWorks :many
SELECT file_id, replaced, at FROM files_imported
WHERE work_id IN (sqlc.slice(work_ids)) AND file_id IS NOT NULL ORDER BY file_id, at, id;

-- name: ListEveryLanding :many
SELECT file_id, replaced, at FROM files_imported WHERE file_id IS NOT NULL ORDER BY file_id, at, id;

-- name: ListImportedIn :many
SELECT file_id, replaced FROM files_imported
WHERE work_id = sqlc.arg(work_id) AND import_id = sqlc.arg(import_id)
ORDER BY at, id;

-- name: DeleteImportedBefore :execrows
DELETE FROM files_imported WHERE id IN (
    SELECT i.id FROM files_imported AS i INDEXED BY files_imported_at WHERE i.at < sqlc.arg(before) ORDER BY i.at LIMIT sqlc.arg(limit));

-- name: DeleteAllMoves :exec
-- A restore drops the moves and renames the Backup caught queued. The scan
-- after it finds each file where it is.
DELETE FROM files_move;

-- name: ListNewestLandings :many
SELECT id, import_id, work_id, items, quality, replaced, at FROM files_imported INDEXED BY files_imported_at
WHERE import_id IS NOT NULL ORDER BY at DESC, id DESC LIMIT sqlc.arg(lim);

-- name: ListLandingsBefore :many
SELECT id, import_id, work_id, items, quality, replaced, at FROM files_imported INDEXED BY files_imported_at
WHERE import_id IS NOT NULL AND (at < sqlc.arg(at) OR (at = sqlc.arg(at) AND id < sqlc.arg(id)))
ORDER BY at DESC, id DESC LIMIT sqlc.arg(lim);

-- name: ListLandingsOf :many
SELECT id, import_id, work_id, items, quality, replaced, at FROM files_imported
WHERE import_id IN (sqlc.slice(import_ids)) ORDER BY import_id, at, id;

-- name: ListTalliesSince :many
SELECT import_id, CAST(min(json_array_length(replaced) > 0) AS INTEGER) AS upgraded FROM files_imported
WHERE import_id IN (SELECT DISTINCT i.import_id FROM files_imported i INDEXED BY files_imported_at
    WHERE i.at >= sqlc.arg(since) AND i.import_id IS NOT NULL AND i.placed_by <> 'converted')
GROUP BY import_id ORDER BY import_id;

-- name: PlacesOf :many
-- Where the bytes of each of ids in a root sit: at its move's place while
-- one is pending, else at its path.
SELECT f.id, coalesce(m.sits, f.path) AS place FROM files_file f LEFT JOIN files_move m ON m.file_id = f.id
WHERE f.root_id = sqlc.arg(root_id) AND f.id IN (sqlc.slice(ids))
ORDER BY f.id;

-- name: ListSitsOfWorks :many
SELECT f.id, f.work_id, f.root_id, f.path, m.sits, m.ring, f.size, f.modified_at, f.node_file_id, f.node_volume_id, f.gone_at
FROM files_file f LEFT JOIN files_move m ON m.file_id = f.id
WHERE f.work_id IN (sqlc.slice(work_ids)) ORDER BY f.id;

-- name: SwitchFile :exec
UPDATE files_file SET root_id = sqlc.arg(root_id), modified_at = sqlc.arg(modified_at), node_file_id = sqlc.narg(node_file_id),
    node_volume_id = sqlc.narg(node_volume_id)
WHERE id = sqlc.arg(id);

-- name: ListMadeBefore :many
SELECT id, work_id, derived_from_file_id FROM files_file
WHERE derived = 1 AND derived_target_id = sqlc.arg(target_id) AND conversion_version < sqlc.arg(version) AND gone_at IS NULL
ORDER BY work_id, id;
