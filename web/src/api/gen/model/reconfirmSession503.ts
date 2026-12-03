import type { Problem } from "./problem.ts";
import type { ReconfirmSession503Code } from "./reconfirmSession503Code.ts";

export type ReconfirmSession503 = Problem & {
  code?: ReconfirmSession503Code;
  until?: string;
};
