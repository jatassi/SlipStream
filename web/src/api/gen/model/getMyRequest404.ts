import type { GetMyRequest404Code } from "./getMyRequest404Code.ts";
import type { Problem } from "./problem.ts";

export type GetMyRequest404 = Problem & {
  code?: GetMyRequest404Code;
};
