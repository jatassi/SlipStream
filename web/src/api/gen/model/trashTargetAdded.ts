import type { TargetsImpact } from "./targetsImpact.ts";
import type { TrashTargetRef } from "./trashTargetRef.ts";

export interface TrashTargetAdded {
  impact: TargetsImpact;
  target: TrashTargetRef;
}
