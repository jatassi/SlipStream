import type { GetUpdates409Code } from "./getUpdates409Code.ts";
import type { Problem } from "./problem.ts";

export type GetUpdates409 = Problem & {
  code?: GetUpdates409Code;
};
