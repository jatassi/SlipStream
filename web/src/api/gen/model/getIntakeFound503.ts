import type { GetIntakeFound503Code } from "./getIntakeFound503Code.ts";
import type { Problem } from "./problem.ts";

export type GetIntakeFound503 = Problem & {
  code?: GetIntakeFound503Code;
  until?: string;
};
