import type { GetHome503Code } from "./getHome503Code.ts";
import type { Problem } from "./problem.ts";

export type GetHome503 = Problem & {
  code?: GetHome503Code;
  until?: string;
};
