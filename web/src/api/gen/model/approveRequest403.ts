import type { ApproveRequest403Code } from "./approveRequest403Code.ts";
import type { Problem } from "./problem.ts";

export type ApproveRequest403 = Problem & {
  code?: ApproveRequest403Code;
};
