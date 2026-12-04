import type { RequestsMemberTypeUse } from "./requestsMemberTypeUse.ts";

export interface RequestsMemberStatus {
  autoApprove: boolean;
  /** Whether you get an email when something you requested or follow is ready to watch */
  emailWhenReady: boolean;
  /** Whether SlipStream can send email */
  mailSetUp: boolean;
  /** Whether Members can request anything */
  open: boolean;
  /** Each Content Type Members can request */
  types: RequestsMemberTypeUse[];
  /** The Controller's time zone, as an IANA name, that the week renews in */
  zone: string;
}
