import type { ListRoots503Code } from "./listRoots503Code.ts";
import type { Problem } from "./problem.ts";

export type ListRoots503 = Problem & {
  code?: ListRoots503Code;
  until?: string;
};
