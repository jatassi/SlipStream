import type { EditExposure501Code } from "./editExposure501Code.ts";
import type { Problem } from "./problem.ts";

export type EditExposure501 = Problem & {
  code?: EditExposure501Code;
};
