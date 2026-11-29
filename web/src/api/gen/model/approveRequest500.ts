import type { ApproveRequest500Code } from "./approveRequest500Code.ts";
import type { Problem } from "./problem.ts";

export type ApproveRequest500 = Problem & {
  code?: ApproveRequest500Code;
};
