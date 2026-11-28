import type { IdentityRequestLimit } from "./identityRequestLimit.ts";

export interface IdentityRequestGrant {
  autoApprove: boolean;
  /**
   * A Content Type left out uses the default limit
   * @maxItems 100
   * @nullable
   */
  limits?: IdentityRequestLimit[] | null;
}
