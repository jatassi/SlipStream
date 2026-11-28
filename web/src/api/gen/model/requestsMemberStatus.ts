import type { RequestsMemberTypeUse } from "./requestsMemberTypeUse.ts";

export interface RequestsMemberStatus {
  autoApprove: boolean;
  /** Whether Members can ask for anything */
  open: boolean;
  /** Each Content Type Members can ask for */
  types: RequestsMemberTypeUse[];
  /** The Controller's time zone, as an IANA name, that the week renews in */
  zone: string;
}
