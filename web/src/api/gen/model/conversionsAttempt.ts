import type { ConversionsAttemptCode } from "./conversionsAttemptCode.ts";
import type { ConversionsAttemptOutcome } from "./conversionsAttemptOutcome.ts";

export interface ConversionsAttempt {
  /** The fault; absent when none */
  code?: ConversionsAttemptCode;
  /**
   * null while the attempt runs
   * @nullable
   */
  endedAt: string | null;
  /** @minimum 1 */
  n: number;
  /** The Node's name */
  node: string;
  /** Absent while the attempt runs */
  outcome?: ConversionsAttemptOutcome;
  startedAt: string;
}
