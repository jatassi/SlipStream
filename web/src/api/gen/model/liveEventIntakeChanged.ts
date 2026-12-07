import type { EngineChanged } from "./engineChanged.ts";
import type { LiveEventIntakeChangedEvent } from "./liveEventIntakeChangedEvent.ts";

export interface LiveEventIntakeChanged {
  event: LiveEventIntakeChangedEvent;
  data: EngineChanged;
}
