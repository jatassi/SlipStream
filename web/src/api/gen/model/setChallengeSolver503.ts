import type { Problem } from "./problem.ts";
import type { SetChallengeSolver503Code } from "./setChallengeSolver503Code.ts";

export type SetChallengeSolver503 = Problem & {
  code?: SetChallengeSolver503Code;
  until?: string;
};
