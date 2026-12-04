import type { RequestsOutcome } from "./requestsOutcome.ts";

export interface RequestsOutcomes {
  /** One per id, in the order sent */
  results: RequestsOutcome[];
}
