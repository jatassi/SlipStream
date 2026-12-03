import type { GetRootSettings503Code } from "./getRootSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetRootSettings503 = Problem & {
  code?: GetRootSettings503Code;
  until?: string;
};
