import type { ReachabilityExposureViewKind } from "./reachabilityExposureViewKind.ts";
import type { ReachabilityExposureViewNotice } from "./reachabilityExposureViewNotice.ts";
import type { ReachabilityPortView } from "./reachabilityPortView.ts";

export interface ReachabilityExposureView {
  id: string;
  /** Players who connect over IPv6 are enough, so the route needs no IPv4 */
  ipv6Enough: boolean;
  kind: ReachabilityExposureViewKind;
  /** On a write's answer only. ipv6-enough-off: turning Through the Relay Node on turned IPv6 is enough off */
  notice?: ReachabilityExposureViewNotice;
  /** Null unless the kind is named-port */
  port: ReachabilityPortView | null;
  /** The address players outside the home use; the UI and portal's is Address, and a named port has none */
  public: string;
  /** The route goes through the Relay Node, always for a named port */
  relayed: boolean;
  /** SlipStream UI and portal, the Media Server's name, or the named port */
  subject: string;
}
