import type { GetMemberWork404Code } from "./getMemberWork404Code.ts";
import type { Problem } from "./problem.ts";

export type GetMemberWork404 = Problem & {
  code?: GetMemberWork404Code;
};
