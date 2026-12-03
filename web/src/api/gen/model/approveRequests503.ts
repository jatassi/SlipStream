import type { ApproveRequests503Code } from "./approveRequests503Code.ts";
import type { Problem } from "./problem.ts";

export type ApproveRequests503 = Problem & {
  code?: ApproveRequests503Code;
  until?: string;
};
