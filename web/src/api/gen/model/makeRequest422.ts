import type { MakeRequest422Code } from "./makeRequest422Code.ts";
import type { Problem } from "./problem.ts";

export type MakeRequest422 = Problem & {
  code?: MakeRequest422Code;
};
