-- +goose Up
-- S47 (Subtitle reports). A Member connection or built-in Email that hears
-- request_ready hears a resolved report too; one with it off stays off.
UPDATE notifications_connection
SET events = json_insert(events, '$[#]', 'subtitle_report_resolved')
WHERE owner_id IS NOT NULL
    AND EXISTS (SELECT 1 FROM json_each(notifications_connection.events) WHERE value = 'request_ready')
    AND NOT EXISTS (SELECT 1 FROM json_each(notifications_connection.events) WHERE value = 'subtitle_report_resolved');

-- Every Admin connection hears a report that needs the Admin.
UPDATE notifications_connection
SET events = json_insert(events, '$[#]', 'subtitle_report_needs_you')
WHERE owner_id IS NULL
    AND NOT EXISTS (SELECT 1 FROM json_each(notifications_connection.events) WHERE value = 'subtitle_report_needs_you');
