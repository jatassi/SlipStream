import type { HandoverPairFact } from "./handoverPairFact.ts";

export interface HandoverDetails {
  /** Every live Worker can connect to the target */
  allConnect: boolean;
  /** The Controller's Backups folder becomes a Backup destination */
  homeFolderBecomesDestination: boolean;
  /** The Media Servers whose fallback address is tested again after the change */
  mediaServers: string[];
  /** Bytes the target needs free */
  need: number;
  /** The pairs of Nodes whose Transfers go through the Node link, neither of them the target */
  nodeLinkTransfers: HandoverPairFact[];
  /** The two machines share no network, so pages load through the target */
  pagesThroughTarget: boolean;
  /** The target downloads posters and artwork again */
  postersAgain: boolean;
  /** HTTPS through the Relay Node pauses until the target has its certificate */
  relayHttpsPauses: boolean;
  /** Bytes free on the target */
  targetFree: number;
  targetVersion: string;
}
