import type { ListManualSearchReleases503Code } from "./listManualSearchReleases503Code.ts";
import type { Problem } from "./problem.ts";

export type ListManualSearchReleases503 = Problem & {
  code?: ListManualSearchReleases503Code;
  until?: string;
};
