import type { Problem } from "./problem.ts";
import type { UpdateMemberRequests501Code } from "./updateMemberRequests501Code.ts";

export type UpdateMemberRequests501 = Problem & {
  code?: UpdateMemberRequests501Code;
};
