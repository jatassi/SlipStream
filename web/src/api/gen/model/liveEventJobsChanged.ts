import type { JobsChanged } from "./jobsChanged.ts";
import type { LiveEventJobsChangedEvent } from "./liveEventJobsChangedEvent.ts";

export interface LiveEventJobsChanged {
  event: LiveEventJobsChangedEvent;
  data: JobsChanged;
}
