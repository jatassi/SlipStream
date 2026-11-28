import type { GetMyRequest500Code } from "./getMyRequest500Code.ts";
import type { Problem } from "./problem.ts";

export type GetMyRequest500 = Problem & {
  code?: GetMyRequest500Code;
};
