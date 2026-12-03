import type { Problem } from "./problem.ts";
import type { UpdateMediaServer503Code } from "./updateMediaServer503Code.ts";

export type UpdateMediaServer503 = Problem & {
  code?: UpdateMediaServer503Code;
  until?: string;
};
