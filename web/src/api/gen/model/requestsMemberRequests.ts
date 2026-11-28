import type { RequestsMemberLimit } from "./requestsMemberLimit.ts";

export interface RequestsMemberRequests {
  autoApprove: boolean;
  /** Each Content Type Members can ask for */
  types: RequestsMemberLimit[];
}
