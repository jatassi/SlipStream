import type { Problem } from "./problem.ts";
import type { TestMyEmail500Code } from "./testMyEmail500Code.ts";

export type TestMyEmail500 = Problem & {
  code?: TestMyEmail500Code;
};
