import type { RelayingMoveWaitingOnItem } from "./relayingMoveWaitingOnItem.ts";

export interface RelayingMove {
  /** The old Relay Node, which keeps forwarding until the move ends */
  from: string;
  since: string;
  /** The new Relay Node; absent when the Relaying Role was taken off with no other Node given it */
  to?: string;
  /** What the move still waits on: dns until DNS names only the new Relay Node, plex until plex.tv lists its URL */
  waitingOn: RelayingMoveWaitingOnItem[];
}
