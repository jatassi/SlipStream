import type { LiveEventRequestsListedEvent } from "./liveEventRequestsListedEvent.ts";
import type { RequestsListed } from "./requestsListed.ts";

export interface LiveEventRequestsListed {
  event: LiveEventRequestsListedEvent;
  data: RequestsListed;
}
