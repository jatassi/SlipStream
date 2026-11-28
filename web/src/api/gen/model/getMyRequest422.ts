import type { GetMyRequest422Code } from "./getMyRequest422Code.ts";
import type { Problem } from "./problem.ts";

export type GetMyRequest422 = Problem & {
  code?: GetMyRequest422Code;
};
