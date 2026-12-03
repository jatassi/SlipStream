import type { Problem } from "./problem.ts";
import type { SetNaming503Code } from "./setNaming503Code.ts";

export type SetNaming503 = Problem & {
  code?: SetNaming503Code;
  until?: string;
};
