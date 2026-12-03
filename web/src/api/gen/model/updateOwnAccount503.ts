import type { Problem } from "./problem.ts";
import type { UpdateOwnAccount503Code } from "./updateOwnAccount503Code.ts";

export type UpdateOwnAccount503 = Problem & {
  code?: UpdateOwnAccount503Code;
  until?: string;
};
