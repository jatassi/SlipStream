import type { LiveEventRequestsMyChangedEvent } from "./liveEventRequestsMyChangedEvent.ts";
import type { RequestsMyChanged } from "./requestsMyChanged.ts";

export interface LiveEventRequestsMyChanged {
  event: LiveEventRequestsMyChangedEvent;
  data: RequestsMyChanged;
}
