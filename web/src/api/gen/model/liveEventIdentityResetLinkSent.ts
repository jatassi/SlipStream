import type { IdentityResetLinkSent } from "./identityResetLinkSent.ts";
import type { LiveEventIdentityResetLinkSentEvent } from "./liveEventIdentityResetLinkSentEvent.ts";

export interface LiveEventIdentityResetLinkSent {
  event: LiveEventIdentityResetLinkSentEvent;
  data: IdentityResetLinkSent;
}
