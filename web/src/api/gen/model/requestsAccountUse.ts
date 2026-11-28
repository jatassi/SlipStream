import type { RequestsTypeCount } from "./requestsTypeCount.ts";

export interface RequestsAccountUse {
  accountId: string;
  /**
   * Requests this week that were approved automatically, across every Content Type
   * @minimum 0
   */
  total: number;
  types: RequestsTypeCount[];
}
