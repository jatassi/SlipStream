import type { ImportFolder503Code } from "./importFolder503Code.ts";
import type { Problem } from "./problem.ts";

export type ImportFolder503 = Problem & {
  code?: ImportFolder503Code;
  until?: string;
};
