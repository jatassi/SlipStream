import type { MakeRequest429Code } from "./makeRequest429Code.ts";
import type { Problem } from "./problem.ts";

export type MakeRequest429 = Problem & {
  code?: MakeRequest429Code;
  seconds?: number;
};
