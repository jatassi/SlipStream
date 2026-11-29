import type { RequestsAccountUse } from "./requestsAccountUse.ts";

export interface RequestsUsage {
  /** Each Member with a Request approved automatically this week */
  accounts: RequestsAccountUse[];
}
