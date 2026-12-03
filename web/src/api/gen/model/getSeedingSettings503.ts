import type { GetSeedingSettings503Code } from "./getSeedingSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetSeedingSettings503 = Problem & {
  code?: GetSeedingSettings503Code;
  until?: string;
};
