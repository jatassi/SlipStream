import type { TargetsImpact } from "./targetsImpact.ts";
import type { TrashTargetRef } from "./trashTargetRef.ts";

export interface TrashFirstRunSaved {
  impact: TargetsImpact;
  /** The Targets added, in the rows' order */
  targets: TrashTargetRef[];
}
