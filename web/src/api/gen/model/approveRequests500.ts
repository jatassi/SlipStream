import type { ApproveRequests500Code } from "./approveRequests500Code.ts";
import type { Problem } from "./problem.ts";

export type ApproveRequests500 = Problem & {
  code?: ApproveRequests500Code;
};
