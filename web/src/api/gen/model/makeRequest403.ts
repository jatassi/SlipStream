import type { MakeRequest403Code } from "./makeRequest403Code.ts";
import type { Problem } from "./problem.ts";

export type MakeRequest403 = Problem & {
  code?: MakeRequest403Code;
};
