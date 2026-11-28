import type { MakeRequest500Code } from "./makeRequest500Code.ts";
import type { Problem } from "./problem.ts";

export type MakeRequest500 = Problem & {
  code?: MakeRequest500Code;
};
