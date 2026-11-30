import type { UpdatesDueTonightLeadState } from "./updatesDueTonightLeadState.ts";

export interface UpdatesDueTonightLead {
  /** When the install starts */
  at: string;
  state: UpdatesDueTonightLeadState;
  version: string;
}
