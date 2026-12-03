import type { CreateSignupLink503Code } from "./createSignupLink503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateSignupLink503 = Problem & {
  code?: CreateSignupLink503Code;
  until?: string;
};
