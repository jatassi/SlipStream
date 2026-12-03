import type { CheckMediaServerAccess503Code } from "./checkMediaServerAccess503Code.ts";
import type { Problem } from "./problem.ts";

export type CheckMediaServerAccess503 = Problem & {
  code?: CheckMediaServerAccess503Code;
  until?: string;
};
