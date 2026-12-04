import type { RequestsLevelStageStage } from "./requestsLevelStageStage.ts";
import type { RequestsProgress } from "./requestsProgress.ts";

export interface RequestsLevelStage {
  key: string;
  label: string;
  /** Summed over the level's downloads; null while none downloads */
  progress: RequestsProgress | null;
  stage: RequestsLevelStageStage;
}
