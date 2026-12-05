import type { RestoreSummaryNode } from "./restoreSummaryNode.ts";

export interface RestoreSummary {
  /** The host the Backup's SlipStream address names, where its passkeys work; empty while it set none */
  address: string;
  /** The name of the Controller the Backup is of */
  controller: string;
  /** The names of the Nodes that hold the Backup's destinations. On a new machine the copies taken there after the Backup aren't listed */
  copiesOn: string[];
  /** The Backup is of another machine. Confirm that its Controller stays off */
  newMachine: boolean;
  /**
   * Every Node the Backup lists, the Controller first
   * @nullable
   */
  nodes: RestoreSummaryNode[] | null;
  takenAt: string;
  /** The SlipStream version that took the Backup */
  version: string;
}
