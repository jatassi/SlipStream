import type { MakeRequest401Code } from "./makeRequest401Code.ts";
import type { Problem } from "./problem.ts";

export type MakeRequest401 = Problem & {
  code?: MakeRequest401Code;
};
