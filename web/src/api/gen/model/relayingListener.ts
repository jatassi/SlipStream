import type { RelayingListenerFamily } from "./relayingListenerFamily.ts";
import type { RelayingListenerTransport } from "./relayingListenerTransport.ts";

export interface RelayingListener {
  bound: boolean;
  family: RelayingListenerFamily;
  /** Why it couldn't listen and what to do; absent while it listens */
  problem?: string;
  publicPort: number;
  transport: RelayingListenerTransport;
}
