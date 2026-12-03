import type { GetConversionGroup503Code } from "./getConversionGroup503Code.ts";
import type { Problem } from "./problem.ts";

export type GetConversionGroup503 = Problem & {
  code?: GetConversionGroup503Code;
  until?: string;
};
