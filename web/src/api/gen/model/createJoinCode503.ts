import type { CreateJoinCode503Code } from "./createJoinCode503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateJoinCode503 = Problem & {
  code?: CreateJoinCode503Code;
  until?: string;
};
