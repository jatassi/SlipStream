import type { UpdatesHeldByWaitLeadState } from "./updatesHeldByWaitLeadState.ts";

export interface UpdatesHeldByWaitLead {
  installsAt: string;
  state: UpdatesHeldByWaitLeadState;
  version: string;
  /**
   * The wait after a version is published
   * @minimum 0
   */
  waitSeconds: number;
}
