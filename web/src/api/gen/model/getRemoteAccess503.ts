import type { GetRemoteAccess503Code } from "./getRemoteAccess503Code.ts";
import type { Problem } from "./problem.ts";

export type GetRemoteAccess503 = Problem & {
  code?: GetRemoteAccess503Code;
  until?: string;
};
