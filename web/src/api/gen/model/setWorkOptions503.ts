import type { Problem } from "./problem.ts";
import type { SetWorkOptions503Code } from "./setWorkOptions503Code.ts";

export type SetWorkOptions503 = Problem & {
  code?: SetWorkOptions503Code;
  until?: string;
};
