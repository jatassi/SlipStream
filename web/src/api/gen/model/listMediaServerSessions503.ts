import type { ListMediaServerSessions503Code } from "./listMediaServerSessions503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMediaServerSessions503 = Problem & {
  code?: ListMediaServerSessions503Code;
  until?: string;
};
