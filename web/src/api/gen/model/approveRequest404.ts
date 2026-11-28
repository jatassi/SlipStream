import type { ApproveRequest404Code } from "./approveRequest404Code.ts";
import type { Problem } from "./problem.ts";

export type ApproveRequest404 = Problem & {
  code?: ApproveRequest404Code;
};
