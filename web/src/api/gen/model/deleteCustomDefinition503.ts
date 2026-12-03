import type { DeleteCustomDefinition503Code } from "./deleteCustomDefinition503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteCustomDefinition503 = Problem & {
  code?: DeleteCustomDefinition503Code;
  until?: string;
};
