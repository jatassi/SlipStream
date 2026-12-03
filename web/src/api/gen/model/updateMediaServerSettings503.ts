import type { Problem } from "./problem.ts";
import type { UpdateMediaServerSettings503Code } from "./updateMediaServerSettings503Code.ts";

export type UpdateMediaServerSettings503 = Problem & {
  code?: UpdateMediaServerSettings503Code;
  until?: string;
};
