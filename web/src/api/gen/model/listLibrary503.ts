import type { ListLibrary503Code } from "./listLibrary503Code.ts";
import type { Problem } from "./problem.ts";

export type ListLibrary503 = Problem & {
  code?: ListLibrary503Code;
  until?: string;
};
