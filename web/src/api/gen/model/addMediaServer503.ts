import type { AddMediaServer503Code } from "./addMediaServer503Code.ts";
import type { Problem } from "./problem.ts";

export type AddMediaServer503 = Problem & {
  code?: AddMediaServer503Code;
  until?: string;
};
