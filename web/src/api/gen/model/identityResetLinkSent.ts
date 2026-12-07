export interface IdentityResetLinkSent {
  account: string;
  batch: string;
  /** False when the email didn't go out: copy the link instead */
  sent: boolean;
}
