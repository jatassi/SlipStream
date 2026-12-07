import type { CreateResetLinks401Code } from "./createResetLinks401Code.ts";
import type { Problem } from "./problem.ts";

export type CreateResetLinks401 = Problem & {
  code?: CreateResetLinks401Code;
};
