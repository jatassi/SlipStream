import type { GetAccount503Code } from "./getAccount503Code.ts";
import type { Problem } from "./problem.ts";

export type GetAccount503 = Problem & {
  code?: GetAccount503Code;
  until?: string;
};
