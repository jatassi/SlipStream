import type { ListSubtitleProviders503Code } from "./listSubtitleProviders503Code.ts";
import type { Problem } from "./problem.ts";

export type ListSubtitleProviders503 = Problem & {
  code?: ListSubtitleProviders503Code;
  until?: string;
};
