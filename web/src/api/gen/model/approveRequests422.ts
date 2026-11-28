import type { ApproveRequests422Code } from "./approveRequests422Code.ts";
import type { Problem } from "./problem.ts";

export type ApproveRequests422 = Problem & {
  code?: ApproveRequests422Code;
};
