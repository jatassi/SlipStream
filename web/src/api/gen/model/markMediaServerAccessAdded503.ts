import type { MarkMediaServerAccessAdded503Code } from "./markMediaServerAccessAdded503Code.ts";
import type { Problem } from "./problem.ts";

export type MarkMediaServerAccessAdded503 = Problem & {
  code?: MarkMediaServerAccessAdded503Code;
  until?: string;
};
