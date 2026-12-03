import type { ListQualities503Code } from "./listQualities503Code.ts";
import type { Problem } from "./problem.ts";

export type ListQualities503 = Problem & {
  code?: ListQualities503Code;
  until?: string;
};
