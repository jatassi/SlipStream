import type { GetRequestSettings503Code } from "./getRequestSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequestSettings503 = Problem & {
  code?: GetRequestSettings503Code;
  until?: string;
};
