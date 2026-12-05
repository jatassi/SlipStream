import type { Problem } from "./problem.ts";
import type { TestMyEmail401Code } from "./testMyEmail401Code.ts";

export type TestMyEmail401 = Problem & {
  code?: TestMyEmail401Code;
};
