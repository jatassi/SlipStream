import type { UpdatesOffered } from "./updatesOffered.ts";
import type { UpdatesUnavailable } from "./updatesUnavailable.ts";

export type UpdatesRollback = UpdatesOffered | UpdatesUnavailable;
