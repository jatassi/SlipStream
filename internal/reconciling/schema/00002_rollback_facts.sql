-- +goose Up
-- S57 (Updates and rollback): a manual rollback's facts for its Backup
-- restored row, which is recorded after the record that carried them is
-- gone. NULL for any other restore.
ALTER TABLE reconciling_state ADD COLUMN rolled_back_from TEXT;
ALTER TABLE reconciling_state ADD COLUMN rolled_back_to TEXT;
ALTER TABLE reconciling_state ADD COLUMN rolled_back_by TEXT;
