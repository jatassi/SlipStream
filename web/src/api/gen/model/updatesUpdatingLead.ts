import type { UpdatesUpdatingLeadState } from "./updatesUpdatingLeadState.ts";

export interface UpdatesUpdatingLead {
  /** The Node updating now */
  node: string;
  /**
   * How many other Nodes are already on the new version
   * @minimum 0
   */
  others: number;
  state: UpdatesUpdatingLeadState;
  to: string;
}
