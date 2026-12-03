import type { ListNaming503Code } from "./listNaming503Code.ts";
import type { Problem } from "./problem.ts";

export type ListNaming503 = Problem & {
  code?: ListNaming503Code;
  until?: string;
};
