export interface ReachabilityAddressStep {
  /** The Address today; empty while none is set */
  current: string;
  /** The https:// Address to offer once the certificate for the name is valid; absent before */
  offer?: string;
}
