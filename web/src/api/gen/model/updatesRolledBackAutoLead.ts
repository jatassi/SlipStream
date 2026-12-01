import type { UpdatesRolledBackAutoLeadState } from "./updatesRolledBackAutoLeadState.ts";

export interface UpdatesRolledBackAutoLead {
  /** The version SlipStream went back to */
  back: string;
  /** The version whose start-up check failed */
  failed: string;
  state: UpdatesRolledBackAutoLeadState;
}
