import type { GetMemberWork503Code } from "./getMemberWork503Code.ts";
import type { Problem } from "./problem.ts";

export type GetMemberWork503 = Problem & {
  code?: GetMemberWork503Code;
  until?: string;
};
