import type { GetNodeRelay501Code } from "./getNodeRelay501Code.ts";
import type { Problem } from "./problem.ts";

export type GetNodeRelay501 = Problem & {
  code?: GetNodeRelay501Code;
};
