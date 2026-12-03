import type { GetNode503Code } from "./getNode503Code.ts";
import type { Problem } from "./problem.ts";

export type GetNode503 = Problem & {
  code?: GetNode503Code;
  until?: string;
};
