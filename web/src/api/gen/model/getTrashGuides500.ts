import type { GetTrashGuides500Code } from "./getTrashGuides500Code.ts";
import type { Problem } from "./problem.ts";

export type GetTrashGuides500 = Problem & {
  code?: GetTrashGuides500Code;
};
