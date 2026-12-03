import type { Problem } from "./problem.ts";
import type { SetDownloadClientThresholds503Code } from "./setDownloadClientThresholds503Code.ts";

export type SetDownloadClientThresholds503 = Problem & {
  code?: SetDownloadClientThresholds503Code;
  until?: string;
};
