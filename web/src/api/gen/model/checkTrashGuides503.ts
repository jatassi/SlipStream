import type { CheckTrashGuides503Code } from "./checkTrashGuides503Code.ts";
import type { Problem } from "./problem.ts";

export type CheckTrashGuides503 = Problem & {
  code?: CheckTrashGuides503Code;
  until?: string;
};
