import type { ApproveRequest503Code } from "./approveRequest503Code.ts";
import type { Problem } from "./problem.ts";

export type ApproveRequest503 = Problem & {
  code?: ApproveRequest503Code;
  until?: string;
};
