import type { GetSession503Code } from "./getSession503Code.ts";
import type { Problem } from "./problem.ts";

export type GetSession503 = Problem & {
  code?: GetSession503Code;
  until?: string;
};
