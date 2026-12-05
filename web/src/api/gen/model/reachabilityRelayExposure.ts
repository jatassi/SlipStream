import type { ReachabilityPortView } from "./reachabilityPortView.ts";
import type { ReachabilityRelayExposureKind } from "./reachabilityRelayExposureKind.ts";

export interface ReachabilityRelayExposure {
  id: string;
  ipv6Enough: boolean;
  kind: ReachabilityRelayExposureKind;
  label: string;
  /** Its last verdict is Needs a relay, so the step ticks it unless IPv6 is enough is on */
  needsRelay: boolean;
  /** Null unless the kind is named-port */
  port: ReachabilityPortView | null;
  relayed: boolean;
}
