import type { UpdatesManualRowState } from "./updatesManualRowState.ts";

export interface UpdatesManualRow {
  /** The image to pull, such as ghcr.io/jatassi/slipstream:2.5.1 */
  pull: string;
  state: UpdatesManualRowState;
}
