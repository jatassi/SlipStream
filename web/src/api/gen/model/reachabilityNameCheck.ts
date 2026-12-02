import type { ReachabilityNameCheckVerdict } from "./reachabilityNameCheckVerdict.ts";
import type { ReachabilityRelayAddrs } from "./reachabilityRelayAddrs.ts";
import type { ReachabilitySeenRecord } from "./reachabilitySeenRecord.ts";

export interface ReachabilityNameCheck {
  name: string;
  /** Why the name isn't ready yet and what to do; absent once it names only the Relay Node */
  problem?: string;
  /** What the Relay Node's lookup found */
  seen: ReachabilitySeenRecord[];
  /** When the last address that isn't the Relay Node's expires from caches; absent with none */
  until?: string;
  verdict: ReachabilityNameCheckVerdict;
  /** The records the name needs */
  want: ReachabilityRelayAddrs;
}
