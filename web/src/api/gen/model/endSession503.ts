import type { EndSession503Code } from "./endSession503Code.ts";
import type { Problem } from "./problem.ts";

export type EndSession503 = Problem & {
  code?: EndSession503Code;
  until?: string;
};
