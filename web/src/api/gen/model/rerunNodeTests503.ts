import type { Problem } from "./problem.ts";
import type { RerunNodeTests503Code } from "./rerunNodeTests503Code.ts";

export type RerunNodeTests503 = Problem & {
  code?: RerunNodeTests503Code;
  until?: string;
};
