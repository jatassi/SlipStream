import type { RequestsFollowable } from "./requestsFollowable.ts";
import type { RequestsMemberRequest } from "./requestsMemberRequest.ts";

export interface RequestsMade {
  /** The active Requests that already named some of what you requested, to follow */
  covered: RequestsFollowable[];
  request: RequestsMemberRequest;
}
