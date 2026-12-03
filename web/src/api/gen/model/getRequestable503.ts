import type { GetRequestable503Code } from "./getRequestable503Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequestable503 = Problem & {
  code?: GetRequestable503Code;
  until?: string;
};
