-- +goose Up
-- S52 (Relay Node): the custom URLs SlipStream added to a Plex server for
-- the Relay Node. A URL is claimed here before the write to Plex and settled
-- after it, so only URLs SlipStream added are ever removed.
CREATE TABLE mediaservers_relay_url (
    server_id BLOB NOT NULL REFERENCES mediaservers_server (id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    added_at INTEGER NOT NULL,
    PRIMARY KEY (server_id, url)
) STRICT;
