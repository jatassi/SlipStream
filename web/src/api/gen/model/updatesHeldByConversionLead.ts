import type { UpdatesHeldByConversionLeadState } from "./updatesHeldByConversionLeadState.ts";

export interface UpdatesHeldByConversionLead {
  /** When the next try starts */
  next: string;
  /** The Node a Conversion runs on */
  node: string;
  state: UpdatesHeldByConversionLeadState;
  version: string;
}
