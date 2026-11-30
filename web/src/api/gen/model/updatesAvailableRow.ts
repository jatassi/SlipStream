import type { UpdatesAvailableRowState } from "./updatesAvailableRowState.ts";

export interface UpdatesAvailableRow {
  state: UpdatesAvailableRowState;
  /** The newer version Update now installs */
  version: string;
}
