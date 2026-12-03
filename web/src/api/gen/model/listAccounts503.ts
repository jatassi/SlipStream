import type { ListAccounts503Code } from "./listAccounts503Code.ts";
import type { Problem } from "./problem.ts";

export type ListAccounts503 = Problem & {
  code?: ListAccounts503Code;
  until?: string;
};
