import type { ActOnImportFile503Code } from "./actOnImportFile503Code.ts";
import type { Problem } from "./problem.ts";

export type ActOnImportFile503 = Problem & {
  code?: ActOnImportFile503Code;
  until?: string;
};
