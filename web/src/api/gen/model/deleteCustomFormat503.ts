import type { DeleteCustomFormat503Code } from "./deleteCustomFormat503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteCustomFormat503 = Problem & {
  code?: DeleteCustomFormat503Code;
  until?: string;
};
