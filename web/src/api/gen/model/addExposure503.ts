import type { AddExposure503Code } from "./addExposure503Code.ts";
import type { Problem } from "./problem.ts";

export type AddExposure503 = Problem & {
  code?: AddExposure503Code;
  until?: string;
};
