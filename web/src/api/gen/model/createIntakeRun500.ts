import type { CreateIntakeRun500Code } from "./createIntakeRun500Code.ts";
import type { Problem } from "./problem.ts";

export type CreateIntakeRun500 = Problem & {
  code?: CreateIntakeRun500Code;
};
