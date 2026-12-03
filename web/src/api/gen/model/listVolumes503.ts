import type { ListVolumes503Code } from "./listVolumes503Code.ts";
import type { Problem } from "./problem.ts";

export type ListVolumes503 = Problem & {
  code?: ListVolumes503Code;
  until?: string;
};
