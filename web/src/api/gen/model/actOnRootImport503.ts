import type { ActOnRootImport503Code } from "./actOnRootImport503Code.ts";
import type { Problem } from "./problem.ts";

export type ActOnRootImport503 = Problem & {
  code?: ActOnRootImport503Code;
  until?: string;
};
