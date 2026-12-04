import type { AddTrashTarget503Code } from "./addTrashTarget503Code.ts";
import type { Problem } from "./problem.ts";

export type AddTrashTarget503 = Problem & {
  code?: AddTrashTarget503Code;
  until?: string;
};
