import type { CreateTarget503Code } from "./createTarget503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateTarget503 = Problem & {
  code?: CreateTarget503Code;
  until?: string;
};
