import type { Problem } from "./problem.ts";
import type { RemoveExposure503Code } from "./removeExposure503Code.ts";

export type RemoveExposure503 = Problem & {
  code?: RemoveExposure503Code;
  until?: string;
};
