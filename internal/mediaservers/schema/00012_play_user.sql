-- +goose Up
-- S47 (Subtitle reports): the server's user id of a play, so a Member's
-- last play matches through S43 (Member access to Media Servers)'s rows.
-- Plays from before have none and never match.
ALTER TABLE mediaservers_play ADD COLUMN user_id TEXT CHECK (user_id <> '');
