import type { GetHomeSettings503Code } from "./getHomeSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetHomeSettings503 = Problem & {
  code?: GetHomeSettings503Code;
  until?: string;
};
