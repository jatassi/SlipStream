import type { UpdatesNeedsAdminLeadState } from "./updatesNeedsAdminLeadState.ts";

export interface UpdatesNeedsAdminLead {
  /** The Docker Node to update by hand */
  node: string;
  /** The command that pulls the new image */
  pull: string;
  state: UpdatesNeedsAdminLeadState;
  version: string;
}
