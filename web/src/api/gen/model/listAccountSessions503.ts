import type { ListAccountSessions503Code } from "./listAccountSessions503Code.ts";
import type { Problem } from "./problem.ts";

export type ListAccountSessions503 = Problem & {
  code?: ListAccountSessions503Code;
  until?: string;
};
