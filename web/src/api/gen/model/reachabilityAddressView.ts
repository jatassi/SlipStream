export interface ReachabilityAddressView {
  /** An IPv6 address the Node no longer uses for new connections */
  deprecated: boolean;
  /** An IPv6 privacy address that changes over time */
  temporary: boolean;
  /** The address and its prefix length */
  value: string;
}
