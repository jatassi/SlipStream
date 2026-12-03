import type { ListCuts503Code } from "./listCuts503Code.ts";
import type { Problem } from "./problem.ts";

export type ListCuts503 = Problem & {
  code?: ListCuts503Code;
  until?: string;
};
