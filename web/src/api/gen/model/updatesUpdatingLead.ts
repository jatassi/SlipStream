import type { UpdatesUpdatingLeadState } from "./updatesUpdatingLeadState.ts";

export interface UpdatesUpdatingLead {
  /** The Node updating now */
  node: string;
  /**
   * How many other Nodes still update
   * @minimum 0
   */
  others: number;
  state: UpdatesUpdatingLeadState;
  to: string;
}
