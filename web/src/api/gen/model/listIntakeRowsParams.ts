import type { ListIntakeRowsOutcome } from "./listIntakeRowsOutcome.ts";

export type ListIntakeRowsParams = {
  /**
   * Only rows of this kind
   * @maxLength 64
   */
  kind?: string;
  /**
   * Only rows with this outcome
   */
  outcome?: ListIntakeRowsOutcome;
  /**
   * The next cursor of the page before
   * @maxLength 512
   */
  after?: string;
  /**
   * @minimum 1
   * @maximum 500
   */
  limit?: number;
};
