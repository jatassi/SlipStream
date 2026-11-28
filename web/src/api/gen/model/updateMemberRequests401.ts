import type { Problem } from "./problem.ts";
import type { UpdateMemberRequests401Code } from "./updateMemberRequests401Code.ts";

export type UpdateMemberRequests401 = Problem & {
  code?: UpdateMemberRequests401Code;
};
