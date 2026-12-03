import type { GrabFromManualSearch503Code } from "./grabFromManualSearch503Code.ts";
import type { Problem } from "./problem.ts";

export type GrabFromManualSearch503 = Problem & {
  code?: GrabFromManualSearch503Code;
  until?: string;
};
