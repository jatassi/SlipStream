import type { ListBlocklist503Code } from "./listBlocklist503Code.ts";
import type { Problem } from "./problem.ts";

export type ListBlocklist503 = Problem & {
  code?: ListBlocklist503Code;
  until?: string;
};
