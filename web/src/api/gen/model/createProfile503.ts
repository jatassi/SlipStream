import type { CreateProfile503Code } from "./createProfile503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateProfile503 = Problem & {
  code?: CreateProfile503Code;
  until?: string;
};
