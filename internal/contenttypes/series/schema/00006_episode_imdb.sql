-- +goose Up
ALTER TABLE series_episode DROP COLUMN imdb_id;
