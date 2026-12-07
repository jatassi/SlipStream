import type { IdentityResetLink } from "./identityResetLink.ts";

export interface IdentityResetLinks {
  /** The batch identity.reset-link-sent names as each email settles */
  batch: string;
  /** How long each link works, in seconds */
  lifetime: number;
  /** Shown only in this response */
  links: IdentityResetLink[];
  /** Mail is set up, so the links are emailed one at a time; false: copy them only */
  mail: boolean;
}
