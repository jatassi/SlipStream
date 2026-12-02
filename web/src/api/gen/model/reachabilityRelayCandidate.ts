export interface ReachabilityRelayCandidate {
  /** Sentences on what limits it as a Relay Node, such as needing someone signed in */
  caveats: string[];
  name: string;
  nodeId: string;
  /** Its public IPv4 address */
  public4: string;
}
