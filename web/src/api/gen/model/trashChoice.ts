import type { TrashChoiceChoice } from "./trashChoiceChoice.ts";

export interface TrashChoice {
  choice: TrashChoiceChoice;
  /** The waiting field; omitted for delete, own and reset, which take the whole thing */
  field?: string;
  /** The tracked thing's id */
  tracking: string;
}
