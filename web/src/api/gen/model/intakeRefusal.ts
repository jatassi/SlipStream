import type { IntakeRefusalCode } from "./intakeRefusalCode.ts";

export interface IntakeRefusal {
  code: IntakeRefusalCode;
  /** What to do */
  text: string;
}
