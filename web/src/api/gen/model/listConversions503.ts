import type { ListConversions503Code } from "./listConversions503Code.ts";
import type { Problem } from "./problem.ts";

export type ListConversions503 = Problem & {
  code?: ListConversions503Code;
  until?: string;
};
