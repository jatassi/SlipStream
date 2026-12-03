import type { GetGrab503Code } from "./getGrab503Code.ts";
import type { Problem } from "./problem.ts";

export type GetGrab503 = Problem & {
  code?: GetGrab503Code;
  until?: string;
};
