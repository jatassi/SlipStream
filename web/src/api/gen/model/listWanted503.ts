import type { ListWanted503Code } from "./listWanted503Code.ts";
import type { Problem } from "./problem.ts";

export type ListWanted503 = Problem & {
  code?: ListWanted503Code;
  until?: string;
};
