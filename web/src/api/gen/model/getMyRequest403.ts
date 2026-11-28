import type { GetMyRequest403Code } from "./getMyRequest403Code.ts";
import type { Problem } from "./problem.ts";

export type GetMyRequest403 = Problem & {
  code?: GetMyRequest403Code;
};
