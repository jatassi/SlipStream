import type { GetWork503Code } from "./getWork503Code.ts";
import type { Problem } from "./problem.ts";

export type GetWork503 = Problem & {
  code?: GetWork503Code;
  until?: string;
};
