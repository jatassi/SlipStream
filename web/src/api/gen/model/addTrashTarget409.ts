import type { AddTrashTarget409Code } from "./addTrashTarget409Code.ts";
import type { Problem } from "./problem.ts";
import type { TargetsImpact } from "./targetsImpact.ts";

export type AddTrashTarget409 = Problem & {
  code?: AddTrashTarget409Code;
  impact?: TargetsImpact;
};
