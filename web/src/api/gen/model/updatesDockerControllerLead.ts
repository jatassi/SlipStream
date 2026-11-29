import type { UpdatesDockerControllerLeadState } from "./updatesDockerControllerLeadState.ts";

export interface UpdatesDockerControllerLead {
  /** The command that pulls the new image */
  pull: string;
  state: UpdatesDockerControllerLeadState;
  version: string;
}
