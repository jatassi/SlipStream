import type { RequestsNoun } from "./requestsNoun.ts";

export interface RequestsMemberTypeUse {
  contentType: string;
  /**
   * Requests a week approved automatically; null for No limit
   * @minimum 0
   * @maximum 100
   * @nullable
   */
  limit: number | null;
  noun: RequestsNoun;
  /** When the week renews */
  renewsAt: string;
  /**
   * Requests this week that were approved automatically
   * @minimum 0
   */
  used: number;
}
