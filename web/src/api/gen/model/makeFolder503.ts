import type { MakeFolder503Code } from "./makeFolder503Code.ts";
import type { Problem } from "./problem.ts";

export type MakeFolder503 = Problem & {
  code?: MakeFolder503Code;
  until?: string;
};
