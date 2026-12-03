import type { CreateCustomFormat503Code } from "./createCustomFormat503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateCustomFormat503 = Problem & {
  code?: CreateCustomFormat503Code;
  until?: string;
};
