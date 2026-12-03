import type { Problem } from "./problem.ts";
import type { UpdatePasskey503Code } from "./updatePasskey503Code.ts";

export type UpdatePasskey503 = Problem & {
  code?: UpdatePasskey503Code;
  until?: string;
};
