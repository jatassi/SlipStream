import type { GetNodeConverting503Code } from "./getNodeConverting503Code.ts";
import type { Problem } from "./problem.ts";

export type GetNodeConverting503 = Problem & {
  code?: GetNodeConverting503Code;
  until?: string;
};
