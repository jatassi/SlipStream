import type { Problem } from "./problem.ts";
import type { TestDownloadClientDraft503Code } from "./testDownloadClientDraft503Code.ts";

export type TestDownloadClientDraft503 = Problem & {
  code?: TestDownloadClientDraft503Code;
  until?: string;
};
