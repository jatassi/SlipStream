import type { ListNodes503Code } from "./listNodes503Code.ts";
import type { Problem } from "./problem.ts";

export type ListNodes503 = Problem & {
  code?: ListNodes503Code;
  until?: string;
};
