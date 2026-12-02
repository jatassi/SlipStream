import type { ReachabilityNameCheckVerdict } from "./reachabilityNameCheckVerdict.ts";
import type { ReachabilityRelayAddrs } from "./reachabilityRelayAddrs.ts";
import type { ReachabilitySeenRecord } from "./reachabilitySeenRecord.ts";

export interface ReachabilityNameCheck {
  name: string;
  /** Why the Relay Node's lookup of the name failed and when it looks again; absent when the lookup worked, and verdict then says what the records lack */
  problem?: string;
  /** What the Relay Node's lookup found */
  seen: ReachabilitySeenRecord[];
  /** When the last address that isn't the Relay Node's expires from caches; absent with none */
  until?: string;
  verdict: ReachabilityNameCheckVerdict;
  /** The records the name needs */
  want: ReachabilityRelayAddrs;
}
