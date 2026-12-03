import type { DeleteAccount503Code } from "./deleteAccount503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteAccount503 = Problem & {
  code?: DeleteAccount503Code;
  until?: string;
};
