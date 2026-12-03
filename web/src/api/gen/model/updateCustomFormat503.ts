import type { Problem } from "./problem.ts";
import type { UpdateCustomFormat503Code } from "./updateCustomFormat503Code.ts";

export type UpdateCustomFormat503 = Problem & {
  code?: UpdateCustomFormat503Code;
  until?: string;
};
