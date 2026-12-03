import type { GetTransfer503Code } from "./getTransfer503Code.ts";
import type { Problem } from "./problem.ts";

export type GetTransfer503 = Problem & {
  code?: GetTransfer503Code;
  until?: string;
};
