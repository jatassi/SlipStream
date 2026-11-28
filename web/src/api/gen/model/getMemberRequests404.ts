import type { GetMemberRequests404Code } from "./getMemberRequests404Code.ts";
import type { Problem } from "./problem.ts";

export type GetMemberRequests404 = Problem & {
  code?: GetMemberRequests404Code;
};
