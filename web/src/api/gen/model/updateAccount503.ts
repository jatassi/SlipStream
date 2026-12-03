import type { Problem } from "./problem.ts";
import type { UpdateAccount503Code } from "./updateAccount503Code.ts";

export type UpdateAccount503 = Problem & {
  code?: UpdateAccount503Code;
  until?: string;
};
