import type { ReachabilityExposureViewKind } from "./reachabilityExposureViewKind.ts";
import type { ReachabilityPortView } from "./reachabilityPortView.ts";

export interface ReachabilityExposureView {
  id: string;
  kind: ReachabilityExposureViewKind;
  /** Null unless the kind is named-port */
  port: ReachabilityPortView | null;
  /** The address players outside the home use; the UI and portal's is Address, and a named port has none */
  public: string;
  /** The route goes through the Relay Node, always for a named port */
  relayed: boolean;
  /** SlipStream UI and portal, the Media Server's name, or the named port */
  subject: string;
}
