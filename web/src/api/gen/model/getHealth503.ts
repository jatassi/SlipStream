import type { GetHealth503Code } from "./getHealth503Code.ts";
import type { Problem } from "./problem.ts";

export type GetHealth503 = Problem & {
  code?: GetHealth503Code;
  until?: string;
};
