import type { ApproveRequest401Code } from "./approveRequest401Code.ts";
import type { Problem } from "./problem.ts";

export type ApproveRequest401 = Problem & {
  code?: ApproveRequest401Code;
};
