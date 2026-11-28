import type { DenyRequest422Code } from "./denyRequest422Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequest422 = Problem & {
  code?: DenyRequest422Code;
};
