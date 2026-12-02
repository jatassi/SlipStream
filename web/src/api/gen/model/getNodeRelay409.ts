import type { GetNodeRelay409Code } from "./getNodeRelay409Code.ts";
import type { Problem } from "./problem.ts";

export type GetNodeRelay409 = Problem & {
  code?: GetNodeRelay409Code;
};
