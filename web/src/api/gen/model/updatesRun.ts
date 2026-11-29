import type { UpdatesRunCause } from "./updatesRunCause.ts";
import type { UpdatesRunStep } from "./updatesRunStep.ts";

export interface UpdatesRun {
  /** window: the automatic install; now: Update now; rollback: Roll back */
  cause: UpdatesRunCause;
  from: string;
  /** Each step reached so far, in order */
  steps: UpdatesRunStep[];
  to: string;
}
