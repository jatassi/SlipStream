import type { GetNodeSettings503Code } from "./getNodeSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetNodeSettings503 = Problem & {
  code?: GetNodeSettings503Code;
  until?: string;
};
