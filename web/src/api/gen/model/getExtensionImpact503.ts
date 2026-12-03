import type { GetExtensionImpact503Code } from "./getExtensionImpact503Code.ts";
import type { Problem } from "./problem.ts";

export type GetExtensionImpact503 = Problem & {
  code?: GetExtensionImpact503Code;
  until?: string;
};
