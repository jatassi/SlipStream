import type { AddWork503Code } from "./addWork503Code.ts";
import type { Problem } from "./problem.ts";

export type AddWork503 = Problem & {
  code?: AddWork503Code;
  until?: string;
};
