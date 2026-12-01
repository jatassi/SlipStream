import type { UpdatesRunStepStep } from "./updatesRunStepStep.ts";

export interface UpdatesRunStep {
  /** When the step started */
  at: string;
  step: UpdatesRunStepStep;
}
