import type { GetMailSettings503Code } from "./getMailSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetMailSettings503 = Problem & {
  code?: GetMailSettings503Code;
  until?: string;
};
