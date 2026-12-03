import type { Problem } from "./problem.ts";
import type { UpdateDownloadClient503Code } from "./updateDownloadClient503Code.ts";

export type UpdateDownloadClient503 = Problem & {
  code?: UpdateDownloadClient503Code;
  until?: string;
};
