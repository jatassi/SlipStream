import type { DenyRequest501Code } from "./denyRequest501Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequest501 = Problem & {
  code?: DenyRequest501Code;
};
