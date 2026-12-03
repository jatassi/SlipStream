import type { ClearMetadataKey503Code } from "./clearMetadataKey503Code.ts";
import type { Problem } from "./problem.ts";

export type ClearMetadataKey503 = Problem & {
  code?: ClearMetadataKey503Code;
  until?: string;
};
