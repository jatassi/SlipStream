import type { GetWorkWants503Code } from "./getWorkWants503Code.ts";
import type { Problem } from "./problem.ts";

export type GetWorkWants503 = Problem & {
  code?: GetWorkWants503Code;
  until?: string;
};
