import type { UpdatesDetailsCheckResult } from "./updatesDetailsCheckResult.ts";

export interface UpdatesDetails {
  /** ok: the last check worked; failing: GitHub isn't responding; limited: GitHub is limiting requests from this network */
  checkResult: UpdatesDetailsCheckResult;
  /**
   * The key that verified the candidate's files; null with no candidate
   * @nullable
   */
  keyId: string | null;
  /**
   * When the last check that worked ran; null before one has
   * @nullable
   */
  lastCheck: string | null;
}
