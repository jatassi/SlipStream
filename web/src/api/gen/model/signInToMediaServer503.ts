import type { Problem } from "./problem.ts";
import type { SignInToMediaServer503Code } from "./signInToMediaServer503Code.ts";

export type SignInToMediaServer503 = Problem & {
  code?: SignInToMediaServer503Code;
  until?: string;
};
