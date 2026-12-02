import type { GetNodeRelay422Code } from "./getNodeRelay422Code.ts";
import type { Problem } from "./problem.ts";

export type GetNodeRelay422 = Problem & {
  code?: GetNodeRelay422Code;
};
