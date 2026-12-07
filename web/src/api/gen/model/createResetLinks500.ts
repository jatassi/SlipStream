import type { CreateResetLinks500Code } from "./createResetLinks500Code.ts";
import type { Problem } from "./problem.ts";

export type CreateResetLinks500 = Problem & {
  code?: CreateResetLinks500Code;
};
