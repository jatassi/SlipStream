import type { TrashMark } from "./trashMark.ts";
import type { TrashWaitingField } from "./trashWaitingField.ts";

export interface TrashWaitingThing {
  /** By field */
  fields: TrashWaitingField[];
  tracking: TrashMark;
}
