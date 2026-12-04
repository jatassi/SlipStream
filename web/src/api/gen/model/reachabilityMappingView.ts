import type { ReachabilityMappingViewFamily } from "./reachabilityMappingViewFamily.ts";

export interface ReachabilityMappingView {
  /** The address the IPv6 router opened its firewall to, absent for IPv4 */
  addr?: string;
  /** @nullable */
  expires: string | null;
  external: number;
  family: ReachabilityMappingViewFamily;
  internal: number;
  /** The router took the mapping only with no expiry */
  permanent: boolean;
}
