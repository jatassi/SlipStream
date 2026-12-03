import type { GetMove503Code } from "./getMove503Code.ts";
import type { Problem } from "./problem.ts";

export type GetMove503 = Problem & {
  code?: GetMove503Code;
  until?: string;
};
