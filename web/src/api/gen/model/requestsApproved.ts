import type { RequestsAdminRequest } from "./requestsAdminRequest.ts";

export interface RequestsApproved {
  /** The Items approval monitored */
  itemIds: string[];
  request: RequestsAdminRequest;
  workId: string;
}
