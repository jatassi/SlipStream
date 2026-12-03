import type { DeleteProfile503Code } from "./deleteProfile503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteProfile503 = Problem & {
  code?: DeleteProfile503Code;
  until?: string;
};
