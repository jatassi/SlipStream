import type { Problem } from "./problem.ts";
import type { UpdateNodeConverting503Code } from "./updateNodeConverting503Code.ts";

export type UpdateNodeConverting503 = Problem & {
  code?: UpdateNodeConverting503Code;
  until?: string;
};
