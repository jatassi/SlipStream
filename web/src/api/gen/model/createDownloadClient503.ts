import type { CreateDownloadClient503Code } from "./createDownloadClient503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateDownloadClient503 = Problem & {
  code?: CreateDownloadClient503Code;
  until?: string;
};
