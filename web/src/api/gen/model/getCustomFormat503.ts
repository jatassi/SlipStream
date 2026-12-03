import type { GetCustomFormat503Code } from "./getCustomFormat503Code.ts";
import type { Problem } from "./problem.ts";

export type GetCustomFormat503 = Problem & {
  code?: GetCustomFormat503Code;
  until?: string;
};
