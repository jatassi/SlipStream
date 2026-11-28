import type { MakeRequest501Code } from "./makeRequest501Code.ts";
import type { Problem } from "./problem.ts";

export type MakeRequest501 = Problem & {
  code?: MakeRequest501Code;
};
