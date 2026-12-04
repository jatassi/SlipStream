import type { GetTrashGuides503Code } from "./getTrashGuides503Code.ts";
import type { Problem } from "./problem.ts";

export type GetTrashGuides503 = Problem & {
  code?: GetTrashGuides503Code;
  until?: string;
};
