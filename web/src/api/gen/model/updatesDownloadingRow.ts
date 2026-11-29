import type { UpdatesDownloadingRowState } from "./updatesDownloadingRowState.ts";

export interface UpdatesDownloadingRow {
  /** The Controller downloads this Node's files for it */
  forNode: boolean;
  /**
   * @minimum 0
   * @maximum 100
   */
  percent: number;
  state: UpdatesDownloadingRowState;
  version: string;
}
