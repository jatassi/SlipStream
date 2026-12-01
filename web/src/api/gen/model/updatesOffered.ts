import type { UpdatesOfferedState } from "./updatesOfferedState.ts";

export interface UpdatesOffered {
  state: UpdatesOfferedState;
  /** The version Roll back returns to */
  version: string;
}
