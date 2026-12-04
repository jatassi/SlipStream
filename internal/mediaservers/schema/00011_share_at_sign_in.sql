-- +goose Up
-- S41 (Member portal): share a waiting Plex row when its Member signs in to Plex.
ALTER TABLE mediaservers_member_access
    ADD COLUMN share_at_sign_in INTEGER NOT NULL DEFAULT 0 CHECK (share_at_sign_in IN (0, 1));
