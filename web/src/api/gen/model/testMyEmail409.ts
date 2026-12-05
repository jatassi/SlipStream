import type { Problem } from "./problem.ts";
import type { TestMyEmail409Code } from "./testMyEmail409Code.ts";

export type TestMyEmail409 = Problem & {
  code?: TestMyEmail409Code;
};
