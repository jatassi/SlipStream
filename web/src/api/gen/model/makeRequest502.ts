import type { MakeRequest502Code } from "./makeRequest502Code.ts";
import type { Problem } from "./problem.ts";

export type MakeRequest502 = Problem & {
  code?: MakeRequest502Code;
};
