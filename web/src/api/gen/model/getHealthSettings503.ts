import type { GetHealthSettings503Code } from "./getHealthSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetHealthSettings503 = Problem & {
  code?: GetHealthSettings503Code;
  until?: string;
};
