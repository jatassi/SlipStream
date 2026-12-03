import type { ListContentTypes503Code } from "./listContentTypes503Code.ts";
import type { Problem } from "./problem.ts";

export type ListContentTypes503 = Problem & {
  code?: ListContentTypes503Code;
  until?: string;
};
