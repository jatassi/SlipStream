import type { CancelRequest401Code } from "./cancelRequest401Code.ts";
import type { Problem } from "./problem.ts";

export type CancelRequest401 = Problem & {
  code?: CancelRequest401Code;
};
