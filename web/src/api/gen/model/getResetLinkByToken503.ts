import type { GetResetLinkByToken503Code } from "./getResetLinkByToken503Code.ts";
import type { Problem } from "./problem.ts";

export type GetResetLinkByToken503 = Problem & {
  code?: GetResetLinkByToken503Code;
  until?: string;
};
