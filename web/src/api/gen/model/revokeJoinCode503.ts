import type { Problem } from "./problem.ts";
import type { RevokeJoinCode503Code } from "./revokeJoinCode503Code.ts";

export type RevokeJoinCode503 = Problem & {
  code?: RevokeJoinCode503Code;
  until?: string;
};
