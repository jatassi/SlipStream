import type { GetMemberRequests503Code } from "./getMemberRequests503Code.ts";
import type { Problem } from "./problem.ts";

export type GetMemberRequests503 = Problem & {
  code?: GetMemberRequests503Code;
  until?: string;
};
