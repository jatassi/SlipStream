import type { ApproveRequest422Code } from "./approveRequest422Code.ts";
import type { Problem } from "./problem.ts";

export type ApproveRequest422 = Problem & {
  code?: ApproveRequest422Code;
};
