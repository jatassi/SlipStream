import type { DenyRequest500Code } from "./denyRequest500Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequest500 = Problem & {
  code?: DenyRequest500Code;
};
