import type { GetFirstRun503Code } from "./getFirstRun503Code.ts";
import type { Problem } from "./problem.ts";

export type GetFirstRun503 = Problem & {
  code?: GetFirstRun503Code;
  until?: string;
};
