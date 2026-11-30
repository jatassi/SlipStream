import type { UpdatesAvailableRow } from "./updatesAvailableRow.ts";
import type { UpdatesDevelopmentRow } from "./updatesDevelopmentRow.ts";
import type { UpdatesDownloadingRow } from "./updatesDownloadingRow.ts";
import type { UpdatesFailedRow } from "./updatesFailedRow.ts";
import type { UpdatesFinishingJobsRow } from "./updatesFinishingJobsRow.ts";
import type { UpdatesManualRow } from "./updatesManualRow.ts";
import type { UpdatesOfflineRow } from "./updatesOfflineRow.ts";
import type { UpdatesRestartingRow } from "./updatesRestartingRow.ts";
import type { UpdatesStartupCheckRow } from "./updatesStartupCheckRow.ts";
import type { UpdatesUpToDateRow } from "./updatesUpToDateRow.ts";

export type UpdatesNodeRow =
  | UpdatesUpToDateRow
  | UpdatesAvailableRow
  | UpdatesDownloadingRow
  | UpdatesFinishingJobsRow
  | UpdatesRestartingRow
  | UpdatesStartupCheckRow
  | UpdatesFailedRow
  | UpdatesManualRow
  | UpdatesOfflineRow
  | UpdatesDevelopmentRow;
