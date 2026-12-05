export interface ReachabilityIpv6EnoughView {
  /** The confirm dialog's lines: who can't connect with the switch on, from the last check; empty turns it on with no dialog */
  cutOff: string[];
  on: boolean;
  /** The route goes through the Relay Node, so the switch is disabled */
  relayed: boolean;
  /** Why the switch is disabled, while relayed */
  relayedNote?: string;
}
