export interface ReachabilityRelayAddrs {
  /** The Relay Node's public IPv4 address */
  a: string;
  /** Its global IPv6 address; empty when it has none, and the name then needs no AAAA record */
  aaaa: string;
}
