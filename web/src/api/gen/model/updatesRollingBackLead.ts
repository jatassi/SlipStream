import type { UpdatesRollingBackLeadState } from "./updatesRollingBackLeadState.ts";

export interface UpdatesRollingBackLead {
  state: UpdatesRollingBackLeadState;
  to: string;
}
