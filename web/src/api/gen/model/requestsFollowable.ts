import type { RequestsFollowableStage } from "./requestsFollowableStage.ts";
import type { RequestsPicks } from "./requestsPicks.ts";

export interface RequestsFollowable {
  /** What it already requests of what you requested */
  covers: RequestsPicks;
  /** Whether the caller follows it */
  following: boolean;
  id: string;
  /**
   * The requester's display name; null for a Former Member
   * @nullable
   */
  requester: string | null;
  stage: RequestsFollowableStage;
}
