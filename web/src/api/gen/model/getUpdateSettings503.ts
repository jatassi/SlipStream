import type { GetUpdateSettings503Code } from "./getUpdateSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetUpdateSettings503 = Problem & {
  code?: GetUpdateSettings503Code;
  until?: string;
};
