import type { HandoverRefusalReason } from "./handoverRefusalReason.ts";

export interface HandoverRefusal {
  /** Bytes free on the target; set when reason is space */
  free?: number;
  /** Bytes the target needs free; set when reason is space */
  need?: number;
  reason: HandoverRefusalReason;
  /** Set when reason is version */
  selfVersion?: string;
  /** Set when reason is version */
  targetVersion?: string;
}
