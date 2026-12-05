-- +goose Up
ALTER TABLE mail_settings ADD COLUMN saved_at INTEGER;
