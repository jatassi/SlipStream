import type { DialForCode503Code } from "./dialForCode503Code.ts";
import type { Problem } from "./problem.ts";

export type DialForCode503 = Problem & {
  code?: DialForCode503Code;
  until?: string;
};
