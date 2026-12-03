import type { CreateSession503Code } from "./createSession503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateSession503 = Problem & {
  code?: CreateSession503Code;
  until?: string;
};
