import type { DeletePasskey503Code } from "./deletePasskey503Code.ts";
import type { Problem } from "./problem.ts";

export type DeletePasskey503 = Problem & {
  code?: DeletePasskey503Code;
  until?: string;
};
