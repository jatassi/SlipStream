import type { HistoryCleared } from "./historyCleared.ts";
import type { LiveEventHistoryClearedEvent } from "./liveEventHistoryClearedEvent.ts";

export interface LiveEventHistoryCleared {
  event: LiveEventHistoryClearedEvent;
  data: HistoryCleared;
}
