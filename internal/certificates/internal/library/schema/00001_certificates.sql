-- +goose Up
-- S52 (Relay Node). The certificate settings, in library.db so a Backup
-- carries the accepted terms and the sealed EAB key. certificates is the
-- only writer.
CREATE TABLE certificates_settings (
    id INTEGER PRIMARY KEY NOT NULL CHECK (id = 1),
    -- NULL until the Admin names the address in the DNS step.
    name TEXT,
    source TEXT NOT NULL DEFAULT 'lets-encrypt' CHECK (source IN ('lets-encrypt', 'other-ca', 'files')),
    directory TEXT,
    eab_key_id TEXT,
    eab_key_sealed BLOB,
    cert_file TEXT,
    key_file TEXT,
    -- Shape only: the setting declarations hold the defaults.
    renew_share INTEGER CHECK (renew_share BETWEEN 10 AND 50),
    warn_within_seconds INTEGER CHECK (warn_within_seconds BETWEEN 86400 AND 5184000),
    -- The last terms the Admin accepted, and the directory that listed them.
    terms_directory TEXT,
    terms_url TEXT,
    CHECK ((eab_key_id IS NULL) = (eab_key_sealed IS NULL)),
    CHECK ((terms_directory IS NULL) = (terms_url IS NULL)),
    CHECK (source <> 'other-ca' OR directory IS NOT NULL),
    CHECK (source <> 'files' OR (cert_file IS NOT NULL AND key_file IS NOT NULL))
) STRICT;
INSERT INTO certificates_settings (id) VALUES (1);
