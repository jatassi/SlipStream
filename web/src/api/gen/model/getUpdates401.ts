import type { GetUpdates401Code } from "./getUpdates401Code.ts";
import type { Problem } from "./problem.ts";

export type GetUpdates401 = Problem & {
  code?: GetUpdates401Code;
};
