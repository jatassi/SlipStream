import type { GetJoinCode503Code } from "./getJoinCode503Code.ts";
import type { Problem } from "./problem.ts";

export type GetJoinCode503 = Problem & {
  code?: GetJoinCode503Code;
  until?: string;
};
