import type { GetHandover401Code } from "./getHandover401Code.ts";
import type { Problem } from "./problem.ts";

export type GetHandover401 = Problem & {
  code?: GetHandover401Code;
};
