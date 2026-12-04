import type { Problem } from "./problem.ts";
import type { SetTrashFileNames401Code } from "./setTrashFileNames401Code.ts";

export type SetTrashFileNames401 = Problem & {
  code?: SetTrashFileNames401Code;
};
