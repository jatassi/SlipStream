import type { DeleteHealthVolume503Code } from "./deleteHealthVolume503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteHealthVolume503 = Problem & {
  code?: DeleteHealthVolume503Code;
  until?: string;
};
