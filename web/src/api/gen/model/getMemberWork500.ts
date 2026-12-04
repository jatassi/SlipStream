import type { GetMemberWork500Code } from "./getMemberWork500Code.ts";
import type { Problem } from "./problem.ts";

export type GetMemberWork500 = Problem & {
  code?: GetMemberWork500Code;
};
