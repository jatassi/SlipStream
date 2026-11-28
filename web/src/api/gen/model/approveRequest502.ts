import type { ApproveRequest502Code } from "./approveRequest502Code.ts";
import type { Problem } from "./problem.ts";

export type ApproveRequest502 = Problem & {
  code?: ApproveRequest502Code;
};
