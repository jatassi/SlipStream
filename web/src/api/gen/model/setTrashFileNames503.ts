import type { Problem } from "./problem.ts";
import type { SetTrashFileNames503Code } from "./setTrashFileNames503Code.ts";

export type SetTrashFileNames503 = Problem & {
  code?: SetTrashFileNames503Code;
  until?: string;
};
