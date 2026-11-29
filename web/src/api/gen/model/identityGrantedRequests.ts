import type { IdentityGrantedLimit } from "./identityGrantedLimit.ts";

export interface IdentityGrantedRequests {
  autoApprove: boolean;
  /** A Content Type left out uses the default limit */
  limits: IdentityGrantedLimit[];
}
