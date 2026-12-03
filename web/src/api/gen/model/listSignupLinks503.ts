import type { ListSignupLinks503Code } from "./listSignupLinks503Code.ts";
import type { Problem } from "./problem.ts";

export type ListSignupLinks503 = Problem & {
  code?: ListSignupLinks503Code;
  until?: string;
};
