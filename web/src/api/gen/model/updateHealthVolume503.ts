import type { Problem } from "./problem.ts";
import type { UpdateHealthVolume503Code } from "./updateHealthVolume503Code.ts";

export type UpdateHealthVolume503 = Problem & {
  code?: UpdateHealthVolume503Code;
  until?: string;
};
