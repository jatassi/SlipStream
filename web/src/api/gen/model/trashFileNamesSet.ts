import type { TargetsImpact } from "./targetsImpact.ts";
import type { TrashFileName } from "./trashFileName.ts";

export interface TrashFileNamesSet {
  /** Each template set, by field */
  fileNames: TrashFileName[];
  impact: TargetsImpact;
}
