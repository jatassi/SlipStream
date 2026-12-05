import type { RequestsAdminRequest } from "./requestsAdminRequest.ts";

export interface RequestsApproved {
  /** The released Items approval monitored, for Manual search */
  itemIds: string[];
  request: RequestsAdminRequest;
  workId: string;
}
