-- +goose Up
-- S52 (Relay Node): the IPv6 prefix that groups sign-in attempts as one
-- client. NULL is the default /64, as the 00003 override columns are.
ALTER TABLE identity_settings ADD COLUMN ipv6_prefix INTEGER CHECK (ipv6_prefix BETWEEN 32 AND 128);
