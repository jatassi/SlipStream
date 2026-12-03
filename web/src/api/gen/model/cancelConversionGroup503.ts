import type { CancelConversionGroup503Code } from "./cancelConversionGroup503Code.ts";
import type { Problem } from "./problem.ts";

export type CancelConversionGroup503 = Problem & {
  code?: CancelConversionGroup503Code;
  until?: string;
};
