import type { DenyRequest409Code } from "./denyRequest409Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequest409 = Problem & {
  code?: DenyRequest409Code;
  decision?: string;
};
