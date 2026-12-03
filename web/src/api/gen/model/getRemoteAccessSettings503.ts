import type { GetRemoteAccessSettings503Code } from "./getRemoteAccessSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetRemoteAccessSettings503 = Problem & {
  code?: GetRemoteAccessSettings503Code;
  until?: string;
};
