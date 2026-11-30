import type { UpdatesRollbackReason } from "./updatesRollbackReason.ts";
import type { UpdatesUnavailableState } from "./updatesUnavailableState.ts";

export interface UpdatesUnavailable {
  reason: UpdatesRollbackReason;
  state: UpdatesUnavailableState;
}
