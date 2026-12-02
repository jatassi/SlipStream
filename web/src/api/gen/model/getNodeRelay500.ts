import type { GetNodeRelay500Code } from "./getNodeRelay500Code.ts";
import type { Problem } from "./problem.ts";

export type GetNodeRelay500 = Problem & {
  code?: GetNodeRelay500Code;
};
