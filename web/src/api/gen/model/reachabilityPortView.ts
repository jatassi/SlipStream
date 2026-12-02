import type { ReachabilityPortViewTransport } from "./reachabilityPortViewTransport.ts";

export interface ReachabilityPortView {
  /** Where the target Node delivers the port, as host:port */
  local: string;
  /** The port the Relay Node listens on */
  publicPort: number;
  /** The Node the Relay Node forwards the port to */
  target: string;
  transport: ReachabilityPortViewTransport;
}
