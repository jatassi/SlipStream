import type { GetSignupLinkByToken503Code } from "./getSignupLinkByToken503Code.ts";
import type { Problem } from "./problem.ts";

export type GetSignupLinkByToken503 = Problem & {
  code?: GetSignupLinkByToken503Code;
  until?: string;
};
