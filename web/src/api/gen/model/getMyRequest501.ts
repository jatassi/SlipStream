import type { GetMyRequest501Code } from "./getMyRequest501Code.ts";
import type { Problem } from "./problem.ts";

export type GetMyRequest501 = Problem & {
  code?: GetMyRequest501Code;
};
