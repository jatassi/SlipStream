import type { ReachabilityPortChange } from "./reachabilityPortChange.ts";

export interface ReachabilityExposureChange {
  /** A named port's new ports and target */
  port?: ReachabilityPortChange;
  /** A Media Server's address players outside the home use */
  public?: string;
  /** Whether the route goes through the Relay Node */
  relayed?: boolean;
}
