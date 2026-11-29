import type { Problem } from "./problem.ts";
import type { UpdateMemberRequests409Code } from "./updateMemberRequests409Code.ts";

export type UpdateMemberRequests409 = Problem & {
  code?: UpdateMemberRequests409Code;
};
