import type { MakeRequest503Code } from "./makeRequest503Code.ts";
import type { Problem } from "./problem.ts";

export type MakeRequest503 = Problem & {
  code?: MakeRequest503Code;
  until?: string;
};
