import type { UpdatesManualRowState } from "./updatesManualRowState.ts";

export interface UpdatesManualRow {
  /** The command that pulls the new image */
  pull: string;
  state: UpdatesManualRowState;
}
