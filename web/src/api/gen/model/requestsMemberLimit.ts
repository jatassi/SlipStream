import type { RequestsNoun } from "./requestsNoun.ts";
import type { RequestsWeekly } from "./requestsWeekly.ts";

export interface RequestsMemberLimit {
  contentType: string;
  /**
   * The default limit; null for No limit
   * @minimum 0
   * @maximum 100
   * @nullable
   */
  default: number | null;
  /**
   * The limit that applies; null for No limit
   * @minimum 0
   * @maximum 100
   * @nullable
   */
  limit: number | null;
  noun: RequestsNoun;
  /** The Account's own limit; null when it uses the default */
  override: RequestsWeekly | null;
  /**
   * Requests this week that were approved automatically
   * @minimum 0
   */
  used: number;
}
