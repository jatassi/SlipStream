import type { ReachabilityRelayListenerFamily } from "./reachabilityRelayListenerFamily.ts";

export interface ReachabilityRelayListener {
  bound: boolean;
  family: ReachabilityRelayListenerFamily;
  /** The route the port is for */
  forward: string;
  /** Why the Relay Node couldn't listen and what to do; absent while it listens */
  problem?: string;
}
