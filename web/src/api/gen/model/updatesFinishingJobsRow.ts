import type { UpdatesFinishingJobsRowState } from "./updatesFinishingJobsRowState.ts";
import type { UpdatesJob } from "./updatesJob.ts";

export interface UpdatesFinishingJobsRow {
  jobs: UpdatesJob[];
  state: UpdatesFinishingJobsRowState;
}
