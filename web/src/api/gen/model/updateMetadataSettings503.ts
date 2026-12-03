import type { Problem } from "./problem.ts";
import type { UpdateMetadataSettings503Code } from "./updateMetadataSettings503Code.ts";

export type UpdateMetadataSettings503 = Problem & {
  code?: UpdateMetadataSettings503Code;
  until?: string;
};
