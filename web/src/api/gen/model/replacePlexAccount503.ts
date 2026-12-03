import type { Problem } from "./problem.ts";
import type { ReplacePlexAccount503Code } from "./replacePlexAccount503Code.ts";

export type ReplacePlexAccount503 = Problem & {
  code?: ReplacePlexAccount503Code;
  until?: string;
};
