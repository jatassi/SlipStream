import type { FilesReadyChanged } from "./filesReadyChanged.ts";
import type { LiveEventFilesReadyChangedEvent } from "./liveEventFilesReadyChangedEvent.ts";

export interface LiveEventFilesReadyChanged {
  event: LiveEventFilesReadyChangedEvent;
  data: FilesReadyChanged;
}
