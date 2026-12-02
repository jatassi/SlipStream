import type { GetNodeRelay404Code } from "./getNodeRelay404Code.ts";
import type { Problem } from "./problem.ts";

export type GetNodeRelay404 = Problem & {
  code?: GetNodeRelay404Code;
};
