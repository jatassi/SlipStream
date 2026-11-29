import type { GetUpdates403Code } from "./getUpdates403Code.ts";
import type { Problem } from "./problem.ts";

export type GetUpdates403 = Problem & {
  code?: GetUpdates403Code;
};
