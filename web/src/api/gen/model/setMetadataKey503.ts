import type { Problem } from "./problem.ts";
import type { SetMetadataKey503Code } from "./setMetadataKey503Code.ts";

export type SetMetadataKey503 = Problem & {
  code?: SetMetadataKey503Code;
  until?: string;
};
