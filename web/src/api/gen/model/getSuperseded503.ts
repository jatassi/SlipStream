import type { GetSuperseded503Code } from "./getSuperseded503Code.ts";
import type { Problem } from "./problem.ts";

export type GetSuperseded503 = Problem & {
  code?: GetSuperseded503Code;
  until?: string;
};
