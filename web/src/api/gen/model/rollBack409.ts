import type { Problem } from "./problem.ts";
import type { RollBack409Code } from "./rollBack409Code.ts";
import type { UpdatesRollbackReason } from "./updatesRollbackReason.ts";

export type RollBack409 = Problem & {
  code?: RollBack409Code;
  reason?: UpdatesRollbackReason;
};
