import type { ReachabilityPortChangeTransport } from "./reachabilityPortChangeTransport.ts";

export interface ReachabilityPortChange {
  /** Where the target Node delivers the port, as host:port; left out, 127.0.0.1 and the public port */
  local?: string;
  /**
   * The port the Relay Node listens on
   * @minimum 1
   * @maximum 65535
   */
  publicPort: number;
  /** The Node the Relay Node forwards the port to */
  target: string;
  transport: ReachabilityPortChangeTransport;
}
