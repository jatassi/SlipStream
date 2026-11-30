import type { UpdatesSkippedLeadState } from "./updatesSkippedLeadState.ts";

export interface UpdatesSkippedLead {
  state: UpdatesSkippedLeadState;
  /** The version an Admin rolled back from, which installs only by Update now */
  version: string;
}
