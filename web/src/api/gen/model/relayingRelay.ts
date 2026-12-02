import type { RelayingForward } from "./relayingForward.ts";
import type { RelayingListener } from "./relayingListener.ts";
import type { RelayingMove } from "./relayingMove.ts";
import type { RelayingTraffic } from "./relayingTraffic.ts";

export interface RelayingRelay {
  /** Each route the Relay Node forwards */
  forwards: RelayingForward[];
  /** Bytes through it in the last 30 UTC days */
  last30: RelayingTraffic;
  /** Each public port per address family */
  listeners: RelayingListener[];
  /** Bytes through it this UTC calendar month */
  month: RelayingTraffic;
  /** The pending move off this Relay Node or onto it; absent without one */
  move?: RelayingMove;
}
