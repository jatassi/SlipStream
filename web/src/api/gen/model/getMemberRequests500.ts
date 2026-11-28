import type { GetMemberRequests500Code } from "./getMemberRequests500Code.ts";
import type { Problem } from "./problem.ts";

export type GetMemberRequests500 = Problem & {
  code?: GetMemberRequests500Code;
};
