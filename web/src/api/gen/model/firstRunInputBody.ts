import type { FirstRunInputBodyFileNames } from "./firstRunInputBodyFileNames.ts";
import type { TrashFirstRunRow } from "./trashFirstRunRow.ts";

export interface FirstRunInputBody {
  /** Whose file names each row's Content Type takes; omitted keeps SlipStream's */
  fileNames?: FirstRunInputBodyFileNames;
  /** One per enabled Content Type reading TRaSH Guides' data */
  rows: TrashFirstRunRow[];
}
