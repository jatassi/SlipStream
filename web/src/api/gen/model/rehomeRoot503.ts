import type { Problem } from "./problem.ts";
import type { RehomeRoot503Code } from "./rehomeRoot503Code.ts";

export type RehomeRoot503 = Problem & {
  code?: RehomeRoot503Code;
  until?: string;
};
