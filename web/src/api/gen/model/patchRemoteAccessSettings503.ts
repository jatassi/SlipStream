import type { PatchRemoteAccessSettings503Code } from "./patchRemoteAccessSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type PatchRemoteAccessSettings503 = Problem & {
  code?: PatchRemoteAccessSettings503Code;
  until?: string;
};
