import type { Problem } from "./problem.ts";
import type { SetWorksProfile503Code } from "./setWorksProfile503Code.ts";

export type SetWorksProfile503 = Problem & {
  code?: SetWorksProfile503Code;
  until?: string;
};
