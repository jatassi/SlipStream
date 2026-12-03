import type { ListMediaServerUsers503Code } from "./listMediaServerUsers503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMediaServerUsers503 = Problem & {
  code?: ListMediaServerUsers503Code;
  until?: string;
};
