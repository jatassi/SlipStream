import type { Problem } from "./problem.ts";
import type { StartHandover404Code } from "./startHandover404Code.ts";

export type StartHandover404 = Problem & {
  code?: StartHandover404Code;
};
