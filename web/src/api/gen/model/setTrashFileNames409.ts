import type { Problem } from "./problem.ts";
import type { SetTrashFileNames409Code } from "./setTrashFileNames409Code.ts";
import type { TargetsImpact } from "./targetsImpact.ts";

export type SetTrashFileNames409 = Problem & {
  code?: SetTrashFileNames409Code;
  impact?: TargetsImpact;
};
