import type { GetMyRequest409Code } from "./getMyRequest409Code.ts";
import type { Problem } from "./problem.ts";

export type GetMyRequest409 = Problem & {
  code?: GetMyRequest409Code;
};
