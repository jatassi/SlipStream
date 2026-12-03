import type { SystemMoving } from "./systemMoving.ts";
import type { SystemPasskeys } from "./systemPasskeys.ts";
import type { SystemRemoved } from "./systemRemoved.ts";
import type { SystemStatusClaim } from "./systemStatusClaim.ts";

export interface SystemStatus {
  claim: SystemStatusClaim;
  /** Set while this Node or its Controller is changing the Controller */
  handover?: SystemMoving;
  /** Whether passkeys work at the address this request used */
  passkeys: SystemPasskeys;
  /** Set on an Unclaimed Node its Controller removed, until it joins again */
  removed?: SystemRemoved;
  /** When this process started. A page waiting out a restart reads a later one once the Node is back */
  startedAt: string;
  /** Whether a restore on another machine replaced this Controller, or an Admin stopped or retired it */
  superseded?: boolean;
}
