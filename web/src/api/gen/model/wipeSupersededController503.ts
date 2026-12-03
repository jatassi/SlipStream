import type { Problem } from "./problem.ts";
import type { WipeSupersededController503Code } from "./wipeSupersededController503Code.ts";

export type WipeSupersededController503 = Problem & {
  code?: WipeSupersededController503Code;
  until?: string;
};
