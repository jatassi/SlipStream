import type { ListHealthVolumes503Code } from "./listHealthVolumes503Code.ts";
import type { Problem } from "./problem.ts";

export type ListHealthVolumes503 = Problem & {
  code?: ListHealthVolumes503Code;
  until?: string;
};
