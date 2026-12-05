import type { Problem } from "./problem.ts";
import type { TestMyEmail503Code } from "./testMyEmail503Code.ts";

export type TestMyEmail503 = Problem & {
  code?: TestMyEmail503Code;
  until?: string;
};
