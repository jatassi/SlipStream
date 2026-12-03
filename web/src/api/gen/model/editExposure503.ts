import type { EditExposure503Code } from "./editExposure503Code.ts";
import type { Problem } from "./problem.ts";

export type EditExposure503 = Problem & {
  code?: EditExposure503Code;
  until?: string;
};
