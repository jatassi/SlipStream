import type { GetNodeRelay503Code } from "./getNodeRelay503Code.ts";
import type { Problem } from "./problem.ts";

export type GetNodeRelay503 = Problem & {
  code?: GetNodeRelay503Code;
  until?: string;
};
