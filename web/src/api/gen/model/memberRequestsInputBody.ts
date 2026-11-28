import type { RequestsLimitInput } from "./requestsLimitInput.ts";

export interface MemberRequestsInputBody {
  autoApprove: boolean;
  /**
   * A Content Type left out uses the default
   * @maxItems 100
   * @nullable
   */
  limits?: RequestsLimitInput[] | null;
}
