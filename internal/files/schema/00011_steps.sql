-- +goose Up
-- S45 (Remux and added audio on downloads): a file an adjustment made
-- names the Target whose choices made it, their version, and what the
-- adjustment did. steps_version alone says the file was adjusted, so it
-- survives the Target.
ALTER TABLE files_file ADD COLUMN steps_target_id BLOB REFERENCES targets_target (id) ON DELETE SET NULL;
ALTER TABLE files_file ADD COLUMN steps_version INTEGER CHECK (steps_version IS NULL OR steps_version >= 1);
ALTER TABLE files_file ADD COLUMN steps_did TEXT CHECK (steps_did IS NULL OR json_valid(steps_did));
CREATE INDEX files_file_steps ON files_file (steps_target_id, steps_version) WHERE steps_version IS NOT NULL;
