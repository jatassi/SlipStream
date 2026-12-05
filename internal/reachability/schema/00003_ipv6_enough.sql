-- +goose Up
-- S60 (IPv6 direct reach). IPv6 is enough: the Exposure is offered over
-- IPv6 alone and IPv4 is never required of it. It is never on with
-- Through the Relay Node, and a named port, which only the relay carries,
-- never has it.
ALTER TABLE reachability_exposure ADD COLUMN ipv6_enough INTEGER NOT NULL DEFAULT 0
    CHECK (ipv6_enough IN (0, 1) AND NOT (relayed = 1 AND ipv6_enough = 1) AND (kind <> 'named-port' OR ipv6_enough = 0));
