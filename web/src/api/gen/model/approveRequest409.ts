import type { ApproveRequest409Code } from "./approveRequest409Code.ts";
import type { Problem } from "./problem.ts";

export type ApproveRequest409 = Problem & {
  code?: ApproveRequest409Code;
  decision?: string;
};
