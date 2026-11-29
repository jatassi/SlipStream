import type { UpdatesNeedsAdminLeadState } from "./updatesNeedsAdminLeadState.ts";

export interface UpdatesNeedsAdminLead {
  /** The Docker Node to update by hand */
  node: string;
  /** The image to pull, such as ghcr.io/jatassi/slipstream:2.5.1 */
  pull: string;
  state: UpdatesNeedsAdminLeadState;
  version: string;
}
