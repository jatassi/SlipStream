import type { Problem } from "./problem.ts";
import type { StartManualSearch503Code } from "./startManualSearch503Code.ts";

export type StartManualSearch503 = Problem & {
  code?: StartManualSearch503Code;
  until?: string;
};
