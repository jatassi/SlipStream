import type { UpdatesBlockKind } from "./updatesBlockKind.ts";
import type { UpdatesNoteSpan } from "./updatesNoteSpan.ts";

export interface UpdatesNoteBlock {
  kind: UpdatesBlockKind;
  /**
   * A heading's level, 1 to 3; 0 for any other block
   * @minimum 0
   * @maximum 3
   */
  level: number;
  spans: UpdatesNoteSpan[];
}
