import type { Problem } from "./problem.ts";
import type { RenameTracker503Code } from "./renameTracker503Code.ts";

export type RenameTracker503 = Problem & {
  code?: RenameTracker503Code;
  until?: string;
};
