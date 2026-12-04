import type { Problem } from "./problem.ts";
import type { TestMyEmail403Code } from "./testMyEmail403Code.ts";

export type TestMyEmail403 = Problem & {
  code?: TestMyEmail403Code;
};
