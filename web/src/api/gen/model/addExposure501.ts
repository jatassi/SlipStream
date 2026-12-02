import type { AddExposure501Code } from "./addExposure501Code.ts";
import type { Problem } from "./problem.ts";

export type AddExposure501 = Problem & {
  code?: AddExposure501Code;
};
