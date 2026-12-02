import type { ReachabilityRelaySeatStanding } from "./reachabilityRelaySeatStanding.ts";

export interface ReachabilityRelaySeat {
  /** Its global IPv6 address; empty when it has none */
  global6: string;
  name: string;
  nodeId: string;
  /** Its public IPv4 address; empty when it has none */
  public4: string;
  standing: ReachabilityRelaySeatStanding;
}
