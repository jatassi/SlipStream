import type { RequestsMemberCounts } from "./requestsMemberCounts.ts";
import type { RequestsMemberRequest } from "./requestsMemberRequest.ts";

export interface RequestsMemberPage {
  /** Your Requests in each view; null for all Members' Requests */
  counts: RequestsMemberCounts | null;
  /** The cursor of the next page; absent on the last */
  next?: string;
  rows: RequestsMemberRequest[];
}
