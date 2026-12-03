import type { EndAccountSession503Code } from "./endAccountSession503Code.ts";
import type { Problem } from "./problem.ts";

export type EndAccountSession503 = Problem & {
  code?: EndAccountSession503Code;
  until?: string;
};
