export interface ReachabilityAddressView {
  /** An IPv6 address the Node no longer uses for new connections */
  deprecated: boolean;
  /** A temporary IPv6 address, which the OS replaces regularly for privacy */
  temporary: boolean;
  /** The address and its prefix length */
  value: string;
}
