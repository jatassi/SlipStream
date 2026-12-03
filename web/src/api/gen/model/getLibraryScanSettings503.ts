import type { GetLibraryScanSettings503Code } from "./getLibraryScanSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetLibraryScanSettings503 = Problem & {
  code?: GetLibraryScanSettings503Code;
  until?: string;
};
