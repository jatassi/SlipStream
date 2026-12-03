import type { Problem } from "./problem.ts";
import type { RemoveMediaServerAccess503Code } from "./removeMediaServerAccess503Code.ts";

export type RemoveMediaServerAccess503 = Problem & {
  code?: RemoveMediaServerAccess503Code;
  until?: string;
};
