import type { Problem } from "./problem.ts";
import type { TestMediaServer503Code } from "./testMediaServer503Code.ts";

export type TestMediaServer503 = Problem & {
  code?: TestMediaServer503Code;
  until?: string;
};
