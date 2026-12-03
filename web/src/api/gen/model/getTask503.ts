import type { GetTask503Code } from "./getTask503Code.ts";
import type { Problem } from "./problem.ts";

export type GetTask503 = Problem & {
  code?: GetTask503Code;
  until?: string;
};
