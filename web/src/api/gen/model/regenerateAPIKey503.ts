import type { Problem } from "./problem.ts";
import type { RegenerateAPIKey503Code } from "./regenerateAPIKey503Code.ts";

export type RegenerateAPIKey503 = Problem & {
  code?: RegenerateAPIKey503Code;
  until?: string;
};
