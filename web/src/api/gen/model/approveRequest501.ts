import type { ApproveRequest501Code } from "./approveRequest501Code.ts";
import type { Problem } from "./problem.ts";

export type ApproveRequest501 = Problem & {
  code?: ApproveRequest501Code;
};
