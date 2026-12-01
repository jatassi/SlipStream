import type { UpdatesCheckFailingLeadState } from "./updatesCheckFailingLeadState.ts";

export interface UpdatesCheckFailingLead {
  /** @minimum 1 */
  nodes: number;
  /** When the check last worked, or first failed */
  since: string;
  state: UpdatesCheckFailingLeadState;
  version: string;
}
