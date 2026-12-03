import type { PatchNodeNetworkSettings503Code } from "./patchNodeNetworkSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type PatchNodeNetworkSettings503 = Problem & {
  code?: PatchNodeNetworkSettings503Code;
  until?: string;
};
