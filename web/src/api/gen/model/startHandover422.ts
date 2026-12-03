import type { Problem } from "./problem.ts";
import type { StartHandover422Code } from "./startHandover422Code.ts";

export type StartHandover422 = Problem & {
  code?: StartHandover422Code;
};
