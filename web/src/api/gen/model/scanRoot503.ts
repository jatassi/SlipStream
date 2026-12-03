import type { Problem } from "./problem.ts";
import type { ScanRoot503Code } from "./scanRoot503Code.ts";

export type ScanRoot503 = Problem & {
  code?: ScanRoot503Code;
  until?: string;
};
