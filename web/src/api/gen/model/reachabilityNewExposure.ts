import type { ReachabilityNewExposureKind } from "./reachabilityNewExposureKind.ts";
import type { ReachabilityNewExposureTransport } from "./reachabilityNewExposureTransport.ts";

export interface ReachabilityNewExposure {
  kind: ReachabilityNewExposureKind;
  /** Where the target Node delivers the port, as host:port, for kind named-port; left out, 127.0.0.1 and the public port */
  local?: string;
  /** The address players outside the home use, for kind media-server */
  public?: string;
  /**
   * The port the Relay Node listens on, for kind named-port
   * @minimum 1
   * @maximum 65535
   */
  publicPort?: number;
  /** The Media Server, for kind media-server */
  serverId?: string;
  /** The Node the Relay Node forwards the port to, for kind named-port */
  target?: string;
  /** For kind named-port */
  transport?: ReachabilityNewExposureTransport;
}
