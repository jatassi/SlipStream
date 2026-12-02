import type { ReachabilitySeenRecordType } from "./reachabilitySeenRecordType.ts";

export interface ReachabilitySeenRecord {
  /** The address is the Relay Node's */
  relay: boolean;
  /** 0 when the lookup didn't report one */
  ttlSeconds: number;
  type: ReachabilitySeenRecordType;
  value: string;
}
