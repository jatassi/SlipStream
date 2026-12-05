import type { MediaserversChangeProblemReason } from "./mediaserversChangeProblemReason.ts";

export interface MediaserversChangeProblem {
  /** The server's own message or the transport error */
  detail?: string;
  reason: MediaserversChangeProblemReason;
}
