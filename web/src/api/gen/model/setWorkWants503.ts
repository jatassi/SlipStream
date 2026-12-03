import type { Problem } from "./problem.ts";
import type { SetWorkWants503Code } from "./setWorkWants503Code.ts";

export type SetWorkWants503 = Problem & {
  code?: SetWorkWants503Code;
  until?: string;
};
