import type { UpdatesSpaceShortLeadState } from "./updatesSpaceShortLeadState.ts";

export interface UpdatesSpaceShortLead {
  /**
   * The space still needed
   * @minimum 1
   */
  bytes: number;
  /** When the next try starts */
  next: string;
  state: UpdatesSpaceShortLeadState;
  version: string;
}
