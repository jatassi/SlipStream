import type { EndAccountSessions503Code } from "./endAccountSessions503Code.ts";
import type { Problem } from "./problem.ts";

export type EndAccountSessions503 = Problem & {
  code?: EndAccountSessions503Code;
  until?: string;
};
