import type { RequestsMemberTypeUse } from "./requestsMemberTypeUse.ts";

export interface RequestsMemberStatus {
  autoApprove: boolean;
  /** Whether Members can request anything */
  open: boolean;
  /** Each Content Type Members can request */
  types: RequestsMemberTypeUse[];
  /** The Controller's time zone, as an IANA name, that the week renews in */
  zone: string;
}
