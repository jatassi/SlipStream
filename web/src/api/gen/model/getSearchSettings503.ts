import type { GetSearchSettings503Code } from "./getSearchSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetSearchSettings503 = Problem & {
  code?: GetSearchSettings503Code;
  until?: string;
};
