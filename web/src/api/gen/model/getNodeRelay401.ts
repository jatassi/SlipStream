import type { GetNodeRelay401Code } from "./getNodeRelay401Code.ts";
import type { Problem } from "./problem.ts";

export type GetNodeRelay401 = Problem & {
  code?: GetNodeRelay401Code;
};
