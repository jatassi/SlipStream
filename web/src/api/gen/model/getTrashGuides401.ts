import type { GetTrashGuides401Code } from "./getTrashGuides401Code.ts";
import type { Problem } from "./problem.ts";

export type GetTrashGuides401 = Problem & {
  code?: GetTrashGuides401Code;
};
