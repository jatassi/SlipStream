import type { RequestsFollowableStage } from "./requestsFollowableStage.ts";

export interface RequestsFollowable {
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
