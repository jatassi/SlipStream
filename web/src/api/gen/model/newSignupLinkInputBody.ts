import type { IdentityRequestGrant } from "./identityRequestGrant.ts";
import type { IdentityServerGrant } from "./identityServerGrant.ts";

export interface NewSignupLinkInputBody {
  /** @maxLength 254 */
  email: string;
  /**
   * The Media Servers to offer the new Member, each shown to Members
   * @maxItems 100
   * @nullable
   */
  mediaServers?: IdentityServerGrant[] | null;
  /** The Member's request settings; absent uses the defaults */
  requests?: IdentityRequestGrant;
}
