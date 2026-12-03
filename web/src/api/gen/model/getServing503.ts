import type { GetServing503Code } from "./getServing503Code.ts";
import type { Problem } from "./problem.ts";

export type GetServing503 = Problem & {
  code?: GetServing503Code;
  until?: string;
};
