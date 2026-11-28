import type { ApproveRequests401Code } from "./approveRequests401Code.ts";
import type { Problem } from "./problem.ts";

export type ApproveRequests401 = Problem & {
  code?: ApproveRequests401Code;
};
