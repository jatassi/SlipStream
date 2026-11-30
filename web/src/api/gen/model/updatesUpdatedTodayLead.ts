import type { UpdatesUpdatedTodayLeadState } from "./updatesUpdatedTodayLeadState.ts";

export interface UpdatesUpdatedTodayLead {
  at: string;
  /**
   * The version Roll back returns to; null while it isn't offered
   * @nullable
   */
  back: string | null;
  state: UpdatesUpdatedTodayLeadState;
  to: string;
}
