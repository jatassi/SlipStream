import type { ForgetFiles503Code } from "./forgetFiles503Code.ts";
import type { Problem } from "./problem.ts";

export type ForgetFiles503 = Problem & {
  code?: ForgetFiles503Code;
  until?: string;
};
