import type { Problem } from "./problem.ts";
import type { TestDownloadClient503Code } from "./testDownloadClient503Code.ts";

export type TestDownloadClient503 = Problem & {
  code?: TestDownloadClient503Code;
  until?: string;
};
