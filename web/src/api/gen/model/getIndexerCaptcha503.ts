import type { GetIndexerCaptcha503Code } from "./getIndexerCaptcha503Code.ts";
import type { Problem } from "./problem.ts";

export type GetIndexerCaptcha503 = Problem & {
  code?: GetIndexerCaptcha503Code;
  until?: string;
};
