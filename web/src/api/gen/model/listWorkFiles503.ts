import type { ListWorkFiles503Code } from "./listWorkFiles503Code.ts";
import type { Problem } from "./problem.ts";

export type ListWorkFiles503 = Problem & {
  code?: ListWorkFiles503Code;
  until?: string;
};
