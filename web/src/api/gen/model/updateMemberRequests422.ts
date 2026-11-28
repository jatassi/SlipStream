import type { Problem } from "./problem.ts";
import type { UpdateMemberRequests422Code } from "./updateMemberRequests422Code.ts";

export type UpdateMemberRequests422 = Problem & {
  code?: UpdateMemberRequests422Code;
};
