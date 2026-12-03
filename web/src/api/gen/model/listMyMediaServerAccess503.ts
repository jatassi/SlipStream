import type { ListMyMediaServerAccess503Code } from "./listMyMediaServerAccess503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMyMediaServerAccess503 = Problem & {
  code?: ListMyMediaServerAccess503Code;
  until?: string;
};
