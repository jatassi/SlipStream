import type { UpdatesDetailsCheckResult } from "./updatesDetailsCheckResult.ts";

export interface UpdatesDetails {
  /** limited: GitHub's rate limit refused the check */
  checkResult: UpdatesDetailsCheckResult;
  /**
   * The key that verified the candidate's files; null with no candidate
   * @nullable
   */
  keyId: string | null;
  /**
   * When SlipStream last asked GitHub for new versions; null before it has
   * @nullable
   */
  lastCheck: string | null;
}
