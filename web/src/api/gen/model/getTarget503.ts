import type { GetTarget503Code } from "./getTarget503Code.ts";
import type { Problem } from "./problem.ts";

export type GetTarget503 = Problem & {
  code?: GetTarget503Code;
  until?: string;
};
