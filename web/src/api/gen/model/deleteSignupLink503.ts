import type { DeleteSignupLink503Code } from "./deleteSignupLink503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteSignupLink503 = Problem & {
  code?: DeleteSignupLink503Code;
  until?: string;
};
