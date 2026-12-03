import type { GetHandover500Code } from "./getHandover500Code.ts";
import type { Problem } from "./problem.ts";

export type GetHandover500 = Problem & {
  code?: GetHandover500Code;
};
