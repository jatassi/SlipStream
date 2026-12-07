import type { IntakeCountOutcome } from "./intakeCountOutcome.ts";

export interface IntakeCount {
  /** setting, mail, client, connection, account, request, member, member-connection, email, indexer, or work:<Content Type> for Works */
  kind: string;
  n: number;
  outcome: IntakeCountOutcome;
}
