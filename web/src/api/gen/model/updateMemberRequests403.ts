import type { Problem } from "./problem.ts";
import type { UpdateMemberRequests403Code } from "./updateMemberRequests403Code.ts";

export type UpdateMemberRequests403 = Problem & {
  code?: UpdateMemberRequests403Code;
};
