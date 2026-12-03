import type { GetDownloadClientSettings503Code } from "./getDownloadClientSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetDownloadClientSettings503 = Problem & {
  code?: GetDownloadClientSettings503Code;
  until?: string;
};
