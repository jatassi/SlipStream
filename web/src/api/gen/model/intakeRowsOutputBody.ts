import type { IntakeRow } from "./intakeRow.ts";

export interface IntakeRowsOutputBody {
  /** The cursor of the next page; absent on the last */
  next?: string;
  rows: IntakeRow[];
}
