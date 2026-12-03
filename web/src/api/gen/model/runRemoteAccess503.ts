import type { Problem } from "./problem.ts";
import type { RunRemoteAccess503Code } from "./runRemoteAccess503Code.ts";

export type RunRemoteAccess503 = Problem & {
  code?: RunRemoteAccess503Code;
  until?: string;
};
