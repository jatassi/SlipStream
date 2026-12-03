import type { GetEmailLinkByToken503Code } from "./getEmailLinkByToken503Code.ts";
import type { Problem } from "./problem.ts";

export type GetEmailLinkByToken503 = Problem & {
  code?: GetEmailLinkByToken503Code;
  until?: string;
};
