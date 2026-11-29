import type { LiveEventUpdatesChangedEvent } from "./liveEventUpdatesChangedEvent.ts";
import type { UpdatesChanged } from "./updatesChanged.ts";

export interface LiveEventUpdatesChanged {
  event: LiveEventUpdatesChangedEvent;
  data: UpdatesChanged;
}
