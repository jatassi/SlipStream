-- name: ReadyPageAdded :many
-- A page of n Works of types with a ready file, newest added first, after
-- the Work after_id added at after_at (from the first when NULL), among
-- only's Works (every Work when NULL). A ready file isn't gone, has no
-- probe error, sits outside the holding folder (held, with its trailing
-- slash) and in no root of lost, and holds a live Item: playable()'s
-- predicate. types, only and lost are JSON arrays.
SELECT w.id, w.content_type, w.key, w.sort_label, w.added_at FROM works_work w
WHERE w.content_type IN (SELECT value FROM json_each(sqlc.arg(types)))
    AND (sqlc.narg(only) IS NULL OR w.id IN (SELECT unhex(replace(value, '-', '')) FROM json_each(sqlc.narg(only))))
    AND (w.added_at < sqlc.narg(after_at) OR (w.added_at = sqlc.narg(after_at) AND w.id < sqlc.arg(after_id)) OR sqlc.narg(after_at) IS NULL)
    AND EXISTS (
        SELECT 1 FROM files_file f
        JOIN files_file_item fi ON fi.file_id = f.id
        JOIN works_item i ON i.id = fi.item_id
        WHERE f.work_id = w.id AND f.gone_at IS NULL AND f.probe_error IS NULL AND i.withdrawn_at IS NULL
            AND substr(f.path, 1, length(sqlc.arg(held))) <> sqlc.arg(held)
            AND f.root_id NOT IN (SELECT unhex(replace(value, '-', '')) FROM json_each(sqlc.arg(lost))))
ORDER BY w.added_at DESC, w.id DESC
LIMIT sqlc.arg(n);

-- name: ReadyPageTitle :many
-- ReadyPageAdded in title order, after the Work after_id titled
-- after_title, from the first when after_title is empty.
SELECT w.id, w.content_type, w.key, w.sort_label, w.added_at FROM works_work w
WHERE w.content_type IN (SELECT value FROM json_each(sqlc.arg(types)))
    AND (sqlc.narg(only) IS NULL OR w.id IN (SELECT unhex(replace(value, '-', '')) FROM json_each(sqlc.narg(only))))
    AND (w.sort_label > sqlc.arg(after_title) OR (w.sort_label = sqlc.arg(after_title) AND w.id > sqlc.arg(after_id)))
    AND EXISTS (
        SELECT 1 FROM files_file f
        JOIN files_file_item fi ON fi.file_id = f.id
        JOIN works_item i ON i.id = fi.item_id
        WHERE f.work_id = w.id AND f.gone_at IS NULL AND f.probe_error IS NULL AND i.withdrawn_at IS NULL
            AND substr(f.path, 1, length(sqlc.arg(held))) <> sqlc.arg(held)
            AND f.root_id NOT IN (SELECT unhex(replace(value, '-', '')) FROM json_each(sqlc.arg(lost))))
ORDER BY w.sort_label, w.id
LIMIT sqlc.arg(n);

-- name: ReadyCount :many
-- How many Works of each of types (a JSON array) have a ready file.
SELECT w.content_type, count(*) AS works FROM works_work w
WHERE w.content_type IN (SELECT value FROM json_each(sqlc.arg(types)))
    AND EXISTS (
        SELECT 1 FROM files_file f
        JOIN files_file_item fi ON fi.file_id = f.id
        JOIN works_item i ON i.id = fi.item_id
        WHERE f.work_id = w.id AND f.gone_at IS NULL AND f.probe_error IS NULL AND i.withdrawn_at IS NULL
            AND substr(f.path, 1, length(sqlc.arg(held))) <> sqlc.arg(held)
            AND f.root_id NOT IN (SELECT unhex(replace(value, '-', '')) FROM json_each(sqlc.arg(lost))))
GROUP BY w.content_type
ORDER BY w.content_type;

-- name: PlayableItems :many
-- Each live Item a ready file holds, of only's Works (every Work when NULL).
SELECT DISTINCT f.work_id, fi.item_id FROM files_file f
JOIN files_file_item fi ON fi.file_id = f.id
JOIN works_item i ON i.id = fi.item_id
WHERE (sqlc.narg(only) IS NULL OR f.work_id IN (SELECT unhex(replace(value, '-', '')) FROM json_each(sqlc.narg(only))))
    AND f.gone_at IS NULL AND f.probe_error IS NULL AND i.withdrawn_at IS NULL
    AND substr(f.path, 1, length(sqlc.arg(held))) <> sqlc.arg(held)
    AND f.root_id NOT IN (SELECT unhex(replace(value, '-', '')) FROM json_each(sqlc.arg(lost)))
ORDER BY f.work_id, fi.item_id;
