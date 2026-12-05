import type { LiveEventTrashChangedEvent } from "./liveEventTrashChangedEvent.ts";
import type { TrashChanged } from "./trashChanged.ts";

export interface LiveEventTrashChanged {
  event: LiveEventTrashChangedEvent;
  data: TrashChanged;
}
