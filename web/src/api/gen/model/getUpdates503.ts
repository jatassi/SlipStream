import type { GetUpdates503Code } from "./getUpdates503Code.ts";
import type { Problem } from "./problem.ts";

export type GetUpdates503 = Problem & {
  code?: GetUpdates503Code;
  until?: string;
};
