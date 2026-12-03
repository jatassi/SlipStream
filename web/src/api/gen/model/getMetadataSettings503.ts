import type { GetMetadataSettings503Code } from "./getMetadataSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetMetadataSettings503 = Problem & {
  code?: GetMetadataSettings503Code;
  until?: string;
};
