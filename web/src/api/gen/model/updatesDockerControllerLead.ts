import type { UpdatesDockerControllerLeadState } from "./updatesDockerControllerLeadState.ts";

export interface UpdatesDockerControllerLead {
  /** The image to pull, such as ghcr.io/jatassi/slipstream:2.5.1 */
  pull: string;
  state: UpdatesDockerControllerLeadState;
  version: string;
}
