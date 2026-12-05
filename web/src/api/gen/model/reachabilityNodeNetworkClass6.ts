/**
 * The Node's IPv6 class; absent while unknown
 */
export type ReachabilityNodeNetworkClass6 =
  | "none"
  | "local-only"
  | "global6"
  | "nptv6"
  | "nat66"
  | "nat66-upstream";
