import type { GetMyRequest401Code } from "./getMyRequest401Code.ts";
import type { Problem } from "./problem.ts";

export type GetMyRequest401 = Problem & {
  code?: GetMyRequest401Code;
};
