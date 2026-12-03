import type { GetChallengeSolver503Code } from "./getChallengeSolver503Code.ts";
import type { Problem } from "./problem.ts";

export type GetChallengeSolver503 = Problem & {
  code?: GetChallengeSolver503Code;
  until?: string;
};
