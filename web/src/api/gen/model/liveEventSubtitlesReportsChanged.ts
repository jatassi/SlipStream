import type { LiveEventSubtitlesReportsChangedEvent } from "./liveEventSubtitlesReportsChangedEvent.ts";
import type { SubtitlesReportsChanged } from "./subtitlesReportsChanged.ts";

export interface LiveEventSubtitlesReportsChanged {
  event: LiveEventSubtitlesReportsChangedEvent;
  data: SubtitlesReportsChanged;
}
