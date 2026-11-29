import type { IdentityPendingLink } from "./identityPendingLink.ts";
import type { MailOutcome } from "./mailOutcome.ts";

export interface IdentityIssuedSignupLink {
  /**
   * Send again only: the names of what the old link offered that the new one doesn't, Media Servers first. A Media Server drops out when it is removed or no longer shown to Members, a Content Type's limit when Members can no longer ask for that type
   * @nullable
   */
  dropped?: string[] | null;
  email: MailOutcome;
  link: IdentityPendingLink;
  /** The link itself, to copy */
  url: string;
}
