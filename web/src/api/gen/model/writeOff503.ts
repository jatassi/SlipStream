import type { Problem } from "./problem.ts";
import type { WriteOff503Code } from "./writeOff503Code.ts";

export type WriteOff503 = Problem & {
  code?: WriteOff503Code;
  until?: string;
};
