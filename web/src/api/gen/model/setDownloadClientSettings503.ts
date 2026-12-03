import type { Problem } from "./problem.ts";
import type { SetDownloadClientSettings503Code } from "./setDownloadClientSettings503Code.ts";

export type SetDownloadClientSettings503 = Problem & {
  code?: SetDownloadClientSettings503Code;
  until?: string;
};
