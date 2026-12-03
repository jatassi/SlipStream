import type { AddCustomDefinition503Code } from "./addCustomDefinition503Code.ts";
import type { Problem } from "./problem.ts";

export type AddCustomDefinition503 = Problem & {
  code?: AddCustomDefinition503Code;
  until?: string;
};
