import type { Problem } from "./problem.ts";
import type { UpdateMemberRequests500Code } from "./updateMemberRequests500Code.ts";

export type UpdateMemberRequests500 = Problem & {
  code?: UpdateMemberRequests500Code;
};
