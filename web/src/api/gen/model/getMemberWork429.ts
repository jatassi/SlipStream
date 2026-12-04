import type { GetMemberWork429Code } from "./getMemberWork429Code.ts";
import type { Problem } from "./problem.ts";

export type GetMemberWork429 = Problem & {
  code?: GetMemberWork429Code;
  seconds?: number;
};
