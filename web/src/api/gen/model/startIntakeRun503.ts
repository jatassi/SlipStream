import type { Problem } from "./problem.ts";
import type { StartIntakeRun503Code } from "./startIntakeRun503Code.ts";

export type StartIntakeRun503 = Problem & {
  code?: StartIntakeRun503Code;
  until?: string;
};
