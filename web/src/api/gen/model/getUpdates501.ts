import type { GetUpdates501Code } from "./getUpdates501Code.ts";
import type { Problem } from "./problem.ts";

export type GetUpdates501 = Problem & {
  code?: GetUpdates501Code;
};
