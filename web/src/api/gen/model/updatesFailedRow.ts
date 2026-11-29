import type { UpdatesFailedRowState } from "./updatesFailedRowState.ts";
import type { UpdatesFailureWord } from "./updatesFailureWord.ts";

export interface UpdatesFailedRow {
  failure: UpdatesFailureWord;
  state: UpdatesFailedRowState;
  /** The version it couldn't update to. Retry tries again */
  version: string;
}
