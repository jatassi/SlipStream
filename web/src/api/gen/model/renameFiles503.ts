import type { Problem } from "./problem.ts";
import type { RenameFiles503Code } from "./renameFiles503Code.ts";

export type RenameFiles503 = Problem & {
  code?: RenameFiles503Code;
  until?: string;
};
