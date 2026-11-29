import type { RequestsMemberRequest } from "./requestsMemberRequest.ts";

export interface RequestsMemberPage {
  /** The cursor of the next page; absent on the last */
  next?: string;
  rows: RequestsMemberRequest[];
}
