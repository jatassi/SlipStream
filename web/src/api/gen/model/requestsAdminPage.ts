import type { RequestsAdminRequest } from "./requestsAdminRequest.ts";
import type { RequestsViewCounts } from "./requestsViewCounts.ts";

export interface RequestsAdminPage {
  counts: RequestsViewCounts;
  /** The cursor of the next page; absent on the last */
  next?: string;
  rows: RequestsAdminRequest[];
}
