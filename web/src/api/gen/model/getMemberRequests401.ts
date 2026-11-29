import type { GetMemberRequests401Code } from "./getMemberRequests401Code.ts";
import type { Problem } from "./problem.ts";

export type GetMemberRequests401 = Problem & {
  code?: GetMemberRequests401Code;
};
