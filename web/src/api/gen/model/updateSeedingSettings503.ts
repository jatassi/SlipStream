import type { Problem } from "./problem.ts";
import type { UpdateSeedingSettings503Code } from "./updateSeedingSettings503Code.ts";

export type UpdateSeedingSettings503 = Problem & {
  code?: UpdateSeedingSettings503Code;
  until?: string;
};
