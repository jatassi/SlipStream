import type { IntakeReason } from "./intakeReason.ts";
import type { IntakeRowOutcome } from "./intakeRowOutcome.ts";

export interface IntakeRow {
  /** A Work's folder in its library root, once found there */
  folder?: string;
  kind: string;
  label: string;
  outcome: IntakeRowOutcome;
  /** Why it stays behind, or how it comes over changed */
  reason?: IntakeReason;
  /** The row's id in the source */
  sourceId: string;
}
