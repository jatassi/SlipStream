import type { LiveEventRequestsChangedEvent } from "./liveEventRequestsChangedEvent.ts";
import type { RequestsChanged } from "./requestsChanged.ts";

export interface LiveEventRequestsChanged {
  event: LiveEventRequestsChangedEvent;
  data: RequestsChanged;
}
