import type { DeleteDownloadClient503Code } from "./deleteDownloadClient503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteDownloadClient503 = Problem & {
  code?: DeleteDownloadClient503Code;
  until?: string;
};
