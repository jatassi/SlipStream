import type { GetHandover409Code } from "./getHandover409Code.ts";
import type { Problem } from "./problem.ts";

export type GetHandover409 = Problem & {
  code?: GetHandover409Code;
};
