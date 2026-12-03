import type { Problem } from "./problem.ts";
import type { UpdateMemberRequests503Code } from "./updateMemberRequests503Code.ts";

export type UpdateMemberRequests503 = Problem & {
  code?: UpdateMemberRequests503Code;
  until?: string;
};
