import type { CheckMyMediaServerAccess503Code } from "./checkMyMediaServerAccess503Code.ts";
import type { Problem } from "./problem.ts";

export type CheckMyMediaServerAccess503 = Problem & {
  code?: CheckMyMediaServerAccess503Code;
  until?: string;
};
