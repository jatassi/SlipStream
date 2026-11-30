import type { GetUpdateSettings500Code } from "./getUpdateSettings500Code.ts";
import type { Problem } from "./problem.ts";

export type GetUpdateSettings500 = Problem & {
  code?: GetUpdateSettings500Code;
};
