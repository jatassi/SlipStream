import type { GetMyRequest503Code } from "./getMyRequest503Code.ts";
import type { Problem } from "./problem.ts";

export type GetMyRequest503 = Problem & {
  code?: GetMyRequest503Code;
  until?: string;
};
