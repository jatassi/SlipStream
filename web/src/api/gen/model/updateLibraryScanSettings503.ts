import type { Problem } from "./problem.ts";
import type { UpdateLibraryScanSettings503Code } from "./updateLibraryScanSettings503Code.ts";

export type UpdateLibraryScanSettings503 = Problem & {
  code?: UpdateLibraryScanSettings503Code;
  until?: string;
};
