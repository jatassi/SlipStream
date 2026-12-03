import type { GetProfile503Code } from "./getProfile503Code.ts";
import type { Problem } from "./problem.ts";

export type GetProfile503 = Problem & {
  code?: GetProfile503Code;
  until?: string;
};
