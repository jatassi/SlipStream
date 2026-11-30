import type { GetUpdates500Code } from "./getUpdates500Code.ts";
import type { Problem } from "./problem.ts";

export type GetUpdates500 = Problem & {
  code?: GetUpdates500Code;
};
