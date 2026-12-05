import type { Problem } from "./problem.ts";
import type { TestMyEmail422Code } from "./testMyEmail422Code.ts";

export type TestMyEmail422 = Problem & {
  code?: TestMyEmail422Code;
  field?: string;
};
