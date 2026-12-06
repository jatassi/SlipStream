import type { LiveEventSubtitlesMyReportsChangedEvent } from "./liveEventSubtitlesMyReportsChangedEvent.ts";
import type { SubtitlesMyReportsChanged } from "./subtitlesMyReportsChanged.ts";

export interface LiveEventSubtitlesMyReportsChanged {
  event: LiveEventSubtitlesMyReportsChangedEvent;
  data: SubtitlesMyReportsChanged;
}
