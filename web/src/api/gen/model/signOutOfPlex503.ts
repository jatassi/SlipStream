import type { Problem } from "./problem.ts";
import type { SignOutOfPlex503Code } from "./signOutOfPlex503Code.ts";

export type SignOutOfPlex503 = Problem & {
  code?: SignOutOfPlex503Code;
  until?: string;
};
