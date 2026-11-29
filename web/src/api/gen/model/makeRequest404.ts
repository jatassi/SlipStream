import type { MakeRequest404Code } from "./makeRequest404Code.ts";
import type { Problem } from "./problem.ts";

export type MakeRequest404 = Problem & {
  code?: MakeRequest404Code;
};
