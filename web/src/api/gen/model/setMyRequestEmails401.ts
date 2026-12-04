import type { Problem } from "./problem.ts";
import type { SetMyRequestEmails401Code } from "./setMyRequestEmails401Code.ts";

export type SetMyRequestEmails401 = Problem & {
  code?: SetMyRequestEmails401Code;
};
