import type { Problem } from "./problem.ts";
import type { UpdateProfile503Code } from "./updateProfile503Code.ts";

export type UpdateProfile503 = Problem & {
  code?: UpdateProfile503Code;
  until?: string;
};
