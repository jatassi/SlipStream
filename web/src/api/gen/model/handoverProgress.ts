import type { HandoverAbandon } from "./handoverAbandon.ts";
import type { HandoverProgressReason } from "./handoverProgressReason.ts";
import type { HandoverProgressSide } from "./handoverProgressSide.ts";
import type { HandoverProgressStage } from "./handoverProgressStage.ts";

export interface HandoverProgress {
  abandon: HandoverAbandon;
  id: string;
  /** About how long the copy takes still; Admins only, while shipping */
  leftSeconds?: number;
  /** The other machine's name */
  peer: string;
  /** Bytes a second; Admins only, while shipping */
  rate?: number;
  /** Why the change didn't finish; set at aborted and abandoned */
  reason?: HandoverProgressReason;
  /** This machine's name */
  self: string;
  /** Bytes copied; Admins only, while shipping */
  sent?: number;
  /** sender is the Controller giving the library, receiver the Node taking it */
  side: HandoverProgressSide;
  stage: HandoverProgressStage;
  /** Bytes to copy; Admins only, while shipping */
  total?: number;
  /** When the pause should end */
  until: string;
}
