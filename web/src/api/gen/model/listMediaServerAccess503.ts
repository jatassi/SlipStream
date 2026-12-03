import type { ListMediaServerAccess503Code } from "./listMediaServerAccess503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMediaServerAccess503 = Problem & {
  code?: ListMediaServerAccess503Code;
  until?: string;
};
