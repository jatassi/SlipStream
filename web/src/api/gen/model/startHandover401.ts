import type { Problem } from "./problem.ts";
import type { StartHandover401Code } from "./startHandover401Code.ts";

export type StartHandover401 = Problem & {
  code?: StartHandover401Code;
};
