import type { GetMemberWork401Code } from "./getMemberWork401Code.ts";
import type { Problem } from "./problem.ts";

export type GetMemberWork401 = Problem & {
  code?: GetMemberWork401Code;
};
