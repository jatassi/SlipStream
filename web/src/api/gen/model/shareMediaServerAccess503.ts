import type { Problem } from "./problem.ts";
import type { ShareMediaServerAccess503Code } from "./shareMediaServerAccess503Code.ts";

export type ShareMediaServerAccess503 = Problem & {
  code?: ShareMediaServerAccess503Code;
  until?: string;
};
