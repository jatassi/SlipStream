import type { ReachabilityMappingViewFamily } from "./reachabilityMappingViewFamily.ts";

export interface ReachabilityMappingView {
  /** The address an IPv6 pinhole opens, absent for IPv4 */
  addr?: string;
  /** @nullable */
  expires: string | null;
  external: number;
  family: ReachabilityMappingViewFamily;
  internal: number;
  /** The router took the mapping only with no expiry */
  permanent: boolean;
}
