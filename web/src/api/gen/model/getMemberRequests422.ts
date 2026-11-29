import type { GetMemberRequests422Code } from "./getMemberRequests422Code.ts";
import type { Problem } from "./problem.ts";

export type GetMemberRequests422 = Problem & {
  code?: GetMemberRequests422Code;
};
