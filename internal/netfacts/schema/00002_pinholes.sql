-- +goose Up
-- S60 (IPv6 direct reach). The table holds IPv6 pinholes beside IPv4
-- mappings, keyed by family and address as well as port: an IPv4 row's
-- address is zero, a pinhole's is the address it opens. external_addr is
-- what a PCP grant assigned, unique_id is IGDv2's pinhole id, and tries
-- and retry_at count a router's answers to ask again later before the
-- mapper takes them as a refusal. SQLite can't change the key in place, so
-- the table is rebuilt; each existing row is an IPv4 mapping.
CREATE TABLE netfacts_mapping_next (
    family INTEGER NOT NULL CHECK (family IN (4, 6)),
    addr BLOB NOT NULL CHECK (length(addr) = 16),
    port INTEGER NOT NULL CHECK (port BETWEEN 1 AND 65535),
    protocol TEXT NOT NULL CHECK (protocol = 'tcp'),
    method TEXT NOT NULL CHECK (method IN ('pcp', 'nat-pmp', 'upnp', 'igd2-pinhole')),
    gateway TEXT NOT NULL,
    external_port INTEGER NOT NULL CHECK (external_port BETWEEN 1 AND 65535),
    external_addr BLOB CHECK (external_addr IS NULL OR length(external_addr) = 16),
    nonce BLOB CHECK (nonce IS NULL OR length(nonce) = 12),
    unique_id INTEGER CHECK (unique_id IS NULL OR unique_id BETWEEN 0 AND 65535),
    asked_at INTEGER NOT NULL,
    granted_at INTEGER,
    -- NULL with granted_at set: a permanent lease (UPnP 725).
    expires_at INTEGER,
    refused TEXT CHECK (refused IS NULL OR refused IN ('other-port', 'not-authorized', 'refused', 'address-mismatch')),
    tries INTEGER NOT NULL DEFAULT 0 CHECK (tries >= 0),
    retry_at INTEGER,
    CHECK (granted_at IS NOT NULL OR expires_at IS NULL),
    CHECK (granted_at IS NULL OR refused IS NULL),
    CHECK (method <> 'pcp' OR nonce IS NOT NULL),
    CHECK (method = 'pcp' OR (family = 4) = (method IN ('nat-pmp', 'upnp'))),
    CHECK (family = 6 OR addr = zeroblob(16)),
    CHECK (family = 4 OR external_port = port),
    CHECK (unique_id IS NULL OR method = 'igd2-pinhole'),
    CHECK (retry_at IS NULL OR (granted_at IS NULL AND refused IS NULL AND tries > 0)),
    PRIMARY KEY (family, addr, port, protocol)
) STRICT;

INSERT INTO netfacts_mapping_next (family, addr, port, protocol, method, gateway, external_port, nonce, asked_at, granted_at, expires_at, refused)
    SELECT 4, zeroblob(16), port, protocol, method, gateway, external_port, nonce, asked_at, granted_at, expires_at, refused FROM netfacts_mapping;

DROP TABLE netfacts_mapping;
ALTER TABLE netfacts_mapping_next RENAME TO netfacts_mapping;
