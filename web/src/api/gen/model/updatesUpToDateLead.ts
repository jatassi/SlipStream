import type { UpdatesUpToDateLeadState } from "./updatesUpToDateLeadState.ts";

export interface UpdatesUpToDateLead {
  /** @minimum 1 */
  nodes: number;
  state: UpdatesUpToDateLeadState;
  version: string;
}
