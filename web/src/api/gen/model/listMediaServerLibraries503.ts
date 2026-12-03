import type { ListMediaServerLibraries503Code } from "./listMediaServerLibraries503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMediaServerLibraries503 = Problem & {
  code?: ListMediaServerLibraries503Code;
  until?: string;
};
