import type { GetTopology503Code } from "./getTopology503Code.ts";
import type { Problem } from "./problem.ts";

export type GetTopology503 = Problem & {
  code?: GetTopology503Code;
  until?: string;
};
