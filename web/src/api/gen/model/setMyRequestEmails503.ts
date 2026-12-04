import type { Problem } from "./problem.ts";
import type { SetMyRequestEmails503Code } from "./setMyRequestEmails503Code.ts";

export type SetMyRequestEmails503 = Problem & {
  code?: SetMyRequestEmails503Code;
  until?: string;
};
