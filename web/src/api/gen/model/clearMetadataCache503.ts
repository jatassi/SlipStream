import type { ClearMetadataCache503Code } from "./clearMetadataCache503Code.ts";
import type { Problem } from "./problem.ts";

export type ClearMetadataCache503 = Problem & {
  code?: ClearMetadataCache503Code;
  until?: string;
};
