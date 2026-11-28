import type { Problem } from "./problem.ts";
import type { UpdateMemberRequests404Code } from "./updateMemberRequests404Code.ts";

export type UpdateMemberRequests404 = Problem & {
  code?: UpdateMemberRequests404Code;
};
