import type { GetManualSearch503Code } from "./getManualSearch503Code.ts";
import type { Problem } from "./problem.ts";

export type GetManualSearch503 = Problem & {
  code?: GetManualSearch503Code;
  until?: string;
};
