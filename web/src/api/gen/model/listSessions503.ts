import type { ListSessions503Code } from "./listSessions503Code.ts";
import type { Problem } from "./problem.ts";

export type ListSessions503 = Problem & {
  code?: ListSessions503Code;
  until?: string;
};
