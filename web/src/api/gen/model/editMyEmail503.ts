import type { EditMyEmail503Code } from "./editMyEmail503Code.ts";
import type { Problem } from "./problem.ts";

export type EditMyEmail503 = Problem & {
  code?: EditMyEmail503Code;
  until?: string;
};
