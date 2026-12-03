import type { Problem } from "./problem.ts";
import type { StartHandover500Code } from "./startHandover500Code.ts";

export type StartHandover500 = Problem & {
  code?: StartHandover500Code;
};
