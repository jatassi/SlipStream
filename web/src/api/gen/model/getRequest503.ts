import type { GetRequest503Code } from "./getRequest503Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequest503 = Problem & {
  code?: GetRequest503Code;
  until?: string;
};
